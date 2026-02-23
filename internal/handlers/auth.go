package handlers

import (
	"choir-web/internal/config"
	"choir-web/internal/middleware"
	"choir-web/internal/models"
	"choir-web/internal/shared"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// AuthHandler handles authentication endpoints
type AuthHandler struct {
	supabase *shared.SupabaseClient
	auth     *shared.SupabaseAuth
	cfg      *config.Config
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(supabase *shared.SupabaseClient, auth *shared.SupabaseAuth, cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		supabase: supabase,
		auth:     auth,
		cfg:      cfg,
	}
}

// Login handles member login
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid request: " + err.Error(),
		})
		return
	}

	// Try to sign in with Supabase Auth
	_, err := h.auth.SignInWithPassword(req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Error:   "Invalid email or password",
		})
		return
	}

	// Get member profile from database
	result, _, err := h.supabase.Table("members").
		Select("*").
		Eq("email", req.Email).
		Execute()

	if err != nil {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Error:   "Member profile not found",
		})
		return
	}

	var members []models.Member
	json.Unmarshal(result, &members)

	if len(members) == 0 {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Error:   "Member profile not found",
		})
		return
	}

	member := members[0]

	// Check if member is active
	if !member.IsActive {
		c.JSON(http.StatusForbidden, models.APIResponse{
			Success: false,
			Error:   "Account is deactivated",
		})
		return
	}

	// Generate JWT token
	claims := &middleware.Claims{
		UserID: member.UserID,
		Email:  member.Email,
		Role:   member.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(h.cfg.TokenExpiry())),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "choir-web",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(h.cfg.JWTSecret))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to generate token",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data: models.LoginResponse{
			Token:     tokenString,
			User:      &member,
			ExpiresAt: claims.ExpiresAt.Unix(),
		},
	})
}

// Register handles member registration with activation token
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid request: " + err.Error(),
		})
		return
	}

	// Validate activation token
	result, _, err := h.supabase.Table("activation_tokens").
		Select("*").
		Eq("token", req.Token).
		Eq("is_used", "false").
		Execute()

	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid or expired activation token",
		})
		return
	}

	var tokens []models.ActivationToken
	json.Unmarshal(result, &tokens)

	if len(tokens) == 0 {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid or expired activation token",
		})
		return
	}

	token := tokens[0]

	// Check if token is expired
	if time.Now().After(token.ExpiresAt) {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Activation token has expired",
		})
		return
	}

	// Check if email matches
	if token.Email != req.Email {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Email does not match token",
		})
		return
	}

	// Create user in Supabase Auth
	_, err = h.auth.SignUp(req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to create account: " + err.Error(),
		})
		return
	}

	// For now, we need to get the user ID. In a real implementation,
	// we'd need to look up the user or use a different approach

	// Generate member number
	memberNumber := generateMemberNumber()

	// Create member profile
	member := models.Member{
		ID:           uuid.New().String(),
		UserID:       uuid.New().String(), // Temporary - would need to get actual user ID
		FullName:     req.FullName,
		Email:        req.Email,
		VoiceType:    req.VoiceType,
		StudyProgram: req.StudyProgram,
		MemberNumber: memberNumber,
		JoinDate:     time.Now(),
		IsActive:     true,
		Role:         "member",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	_, err = h.supabase.Table("members").Insert(member)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to create member profile",
		})
		return
	}

	// Mark token as used
	updateData := map[string]interface{}{
		"is_used": true,
		"used_at": time.Now().Format(time.RFC3339),
	}
	_, err = h.supabase.Table("activation_tokens").
		Select("*").
		Eq("id", token.ID).
		Update(updateData)

	if err != nil {
		// Log error but don't fail the registration
		c.JSON(http.StatusOK, models.APIResponse{
			Success: true,
			Message: "Account created successfully. Please login.",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Account created successfully. Please login.",
	})
}

// ValidateToken validates activation token without creating account
func (h *AuthHandler) ValidateToken(c *gin.Context) {
	var req models.ActivateTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid request: " + err.Error(),
		})
		return
	}

	// Find token
	result, _, err := h.supabase.Table("activation_tokens").
		Select("*").
		Eq("token", req.Token).
		Execute()

	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid token",
		})
		return
	}

	var tokens []models.ActivationToken
	json.Unmarshal(result, &tokens)

	if len(tokens) == 0 {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid token",
		})
		return
	}

	token := tokens[0]

	// Check if token is used
	if token.IsUsed {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Token has already been used",
		})
		return
	}

	// Check if token is expired
	if time.Now().After(token.ExpiresAt) {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Token has expired",
		})
		return
	}

	// Get candidate info
	candResult, _, _ := h.supabase.Table("audition_candidates").
		Select("*").
		Eq("id", token.CandidateID).
		Execute()

	var candidates []models.AuditionCandidate
	json.Unmarshal(candResult, &candidates)

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data: models.ActivateTokenResponse{
			Valid:         true,
			Email:         token.Email,
			CandidateName: "",
			Message:       "Token valid",
		},
	})
}

// GetCurrentUser returns current user info
func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Error:   "Not authenticated",
		})
		return
	}

	result, _, err := h.supabase.Table("members").
		Select("*").
		Eq("user_id", userID).
		Execute()

	if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Error:   "Member profile not found",
		})
		return
	}

	var members []models.Member
	json.Unmarshal(result, &members)

	if len(members) == 0 {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Error:   "Member profile not found",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    members[0],
	})
}

// Logout handles logout
func (h *AuthHandler) Logout(c *gin.Context) {
	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Logged out successfully",
	})
}

// Helper function to generate member number
func generateMemberNumber() string {
	return "M" + time.Now().Format("200601") + uuid.New().String()[:4]
}
