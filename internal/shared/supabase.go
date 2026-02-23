package shared

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// SupabaseClient is a simple HTTP client for Supabase
type SupabaseClient struct {
	URL    string
	APIKey string
	HTTP   *http.Client
}

// NewSupabaseClient creates a new Supabase client
func NewSupabaseClient(url, apiKey string) *SupabaseClient {
	return &SupabaseClient{
		URL:    url,
		APIKey: apiKey,
		HTTP:   &http.Client{},
	}
}

// Table returns a query builder for a table
func (c *SupabaseClient) Table(tableName string) *QueryBuilder {
	return &QueryBuilder{
		client:    c,
		tableName: tableName,
	}
}

// QueryBuilder builds queries for Supabase
type QueryBuilder struct {
	client    *SupabaseClient
	tableName string
	filters   []string
	selects   []string
	orders    string
	ranges    string
	body      interface{}
}

// Select adds select columns
func (q *QueryBuilder) Select(columns string) *QueryBuilder {
	q.selects = append(q.selects, columns)
	return q
}

// Eq adds equality filter
func (q *QueryBuilder) Eq(column, value string) *QueryBuilder {
	q.filters = append(q.filters, fmt.Sprintf("%s=eq.%s", column, value))
	return q
}

// Execute executes the query
func (q *QueryBuilder) Execute() ([]byte, int64, error) {
	url := fmt.Sprintf("%s/rest/v1/%s", q.client.URL, q.tableName)

	if len(q.selects) > 0 {
		url += fmt.Sprintf("?select=%s", strings.Join(q.selects, ","))
	}

	if len(q.filters) > 0 {
		if strings.Contains(url, "?") {
			url += "&" + strings.Join(q.filters, "&")
		} else {
			url += "?" + strings.Join(q.filters, "&")
		}
	}

	if q.orders != "" {
		url += "&order=" + q.orders
	}

	if q.ranges != "" {
		url += "&" + q.ranges
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, 0, err
	}

	req.Header.Set("apikey", q.client.APIKey)
	req.Header.Set("Authorization", "Bearer "+q.client.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := q.client.HTTP.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}

	count := int64(len(body)) // Approximate count

	if resp.StatusCode >= 400 {
		return body, count, fmt.Errorf("API error: %s", string(body))
	}

	return body, count, nil
}

// Insert inserts a record
func (q *QueryBuilder) Insert(body interface{}) ([]byte, error) {
	url := fmt.Sprintf("%s/rest/v1/%s", q.client.URL, q.tableName)

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("apikey", q.client.APIKey)
	req.Header.Set("Authorization", "Bearer "+q.client.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Prefer", "return=representation")

	resp, err := q.client.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return respBody, fmt.Errorf("API error: %s", string(respBody))
	}

	return respBody, nil
}

// Update updates records
func (q *QueryBuilder) Update(body interface{}) ([]byte, error) {
	url := fmt.Sprintf("%s/rest/v1/%s", q.client.URL, q.tableName)

	if len(q.filters) > 0 {
		url += "?" + strings.Join(q.filters, "&")
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("PATCH", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("apikey", q.client.APIKey)
	req.Header.Set("Authorization", "Bearer "+q.client.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Prefer", "return=representation")

	resp, err := q.client.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return respBody, fmt.Errorf("API error: %s", string(respBody))
	}

	return respBody, nil
}

// Delete deletes records
func (q *QueryBuilder) Delete() ([]byte, error) {
	url := fmt.Sprintf("%s/rest/v1/%s", q.client.URL, q.tableName)

	if len(q.filters) > 0 {
		url += "?" + strings.Join(q.filters, "&")
	}

	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("apikey", q.client.APIKey)
	req.Header.Set("Authorization", "Bearer "+q.client.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := q.client.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return respBody, fmt.Errorf("API error: %s", string(respBody))
	}

	return respBody, nil
}

// Order adds ordering
func (q *QueryBuilder) Order(column string, descending bool) *QueryBuilder {
	dir := "asc"
	if descending {
		dir = "desc"
	}
	q.orders = fmt.Sprintf("%s.%s", column, dir)
	return q
}

// Range adds pagination
func (q *QueryBuilder) Range(from, to int) *QueryBuilder {
	q.ranges = fmt.Sprintf("range=%d,%d", from, to)
	return q
}

// SupabaseAuth handles authentication
type SupabaseAuth struct {
	URL    string
	APIKey string
	HTTP   *http.Client
}

// NewSupabaseAuth creates a new auth client
func NewSupabaseAuth(url, apiKey string) *SupabaseAuth {
	return &SupabaseAuth{
		URL:    url,
		APIKey: apiKey,
		HTTP:   &http.Client{},
	}
}

// SignInWithPassword signs in with email and password
func (a *SupabaseAuth) SignInWithPassword(email, password string) (*AuthResponse, error) {
	url := fmt.Sprintf("%s/auth/v1/token?grant_type=password", a.URL)

	body := map[string]string{
		"email":    email,
		"password": password,
	}

	jsonBody, _ := json.Marshal(body)

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("apikey", a.APIKey)
	req.Header.Set("Authorization", "Bearer "+a.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := a.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("Auth error: %s", string(respBody))
	}

	var authResp AuthResponse
	json.Unmarshal(respBody, &authResp)

	return &authResp, nil
}

// SignUp signs up a new user
func (a *SupabaseAuth) SignUp(email, password string) (*AuthResponse, error) {
	url := fmt.Sprintf("%s/auth/v1/signup", a.URL)

	body := map[string]string{
		"email":    email,
		"password": password,
	}

	jsonBody, _ := json.Marshal(body)

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("apikey", a.APIKey)
	req.Header.Set("Authorization", "Bearer "+a.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := a.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("Auth error: %s", string(respBody))
	}

	var authResp AuthResponse
	json.Unmarshal(respBody, &authResp)

	return &authResp, nil
}

// AuthResponse represents auth response
type AuthResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	User         User   `json:"user"`
}

// User represents a Supabase user
type User struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	CreatedAt string `json:"created_at"`
}

// InitSupabase creates and initializes Supabase clients from environment variables
func InitSupabase() (*SupabaseClient, *SupabaseAuth) {
	supabaseURL := os.Getenv("SUPABASE_URL")
	supabaseKey := os.Getenv("SUPABASE_SERVICE_KEY")
	return NewSupabaseClient(supabaseURL, supabaseKey), NewSupabaseAuth(supabaseURL, supabaseKey)
}

// InitEnvFromEnv initializes config from environment variables
func InitEnvFromEnv() (string, string) {
	return os.Getenv("SUPABASE_URL"), os.Getenv("SUPABASE_SERVICE_KEY")
}
