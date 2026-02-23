package handlers

import (
	"choir-web/internal/middleware"
	"choir-web/internal/models"
	"choir-web/internal/shared"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ArticleHandler handles article endpoints
type ArticleHandler struct {
	supabase *shared.SupabaseClient
}

// NewArticleHandler creates a new article handler
func NewArticleHandler(supabase *shared.SupabaseClient) *ArticleHandler {
	return &ArticleHandler{
		supabase: supabase,
	}
}

// GetArticles returns list of articles (public)
func (h *ArticleHandler) GetArticles(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	category := c.Query("category")
	status := c.Query("status")

	offset := (page - 1) * pageSize

	query := h.supabase.Table("articles").
		Select("*,members!inner(full_name)").
		Order("created_at", true).
		Range(offset, offset+pageSize-1)

	if category != "" {
		query.Eq("category", category)
	}

	// For public access, only show published articles
	if status == "" && !middleware.IsAdmin(c) {
		query.Eq("status", "published")
	} else if status != "" {
		query.Eq("status", status)
	}

	result, _, err := query.Execute()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to fetch articles",
		})
		return
	}

	var articles []models.Article
	json.Unmarshal(result, &articles)

	c.JSON(http.StatusOK, models.PaginatedResponse{
		Success:    true,
		Data:       articles,
		TotalCount: int(len(articles)),
		Page:       page,
		PageSize:   pageSize,
	})
}

// GetArticle returns single article
func (h *ArticleHandler) GetArticle(c *gin.Context) {
	slug := c.Param("slug")

	result, _, err := h.supabase.Table("articles").
		Select("*").
		Eq("slug", slug).
		Execute()

	if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Error:   "Article not found",
		})
		return
	}

	var articleList []models.Article
	json.Unmarshal(result, &articleList)

	if len(articleList) == 0 {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Error:   "Article not found",
		})
		return
	}

	article := articleList[0]

	// Check access for draft articles
	if article.Status == "draft" && !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{
			Success: false,
			Error:   "Article not found",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    article,
	})
}

// CreateArticle creates a new article (admin only)
func (h *ArticleHandler) CreateArticle(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{
			Success: false,
			Error:   "Admin access required",
		})
		return
	}

	var req models.CreateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid request: " + err.Error(),
		})
		return
	}

	userID := middleware.GetUserID(c)

	article := models.Article{
		ID:               uuid.New().String(),
		Title:            req.Title,
		Slug:             generateSlug(req.Title),
		Content:          req.Content,
		Excerpt:          req.Excerpt,
		FeaturedImageURL: req.FeaturedImageURL,
		AuthorID:         userID,
		Category:         req.Category,
		Status:           req.Status,
		PublishedAt:      time.Now(),
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	_, err := h.supabase.Table("articles").Insert(article)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to create article: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, models.APIResponse{
		Success: true,
		Data:    article,
	})
}

// UpdateArticle updates an article (admin only)
func (h *ArticleHandler) UpdateArticle(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{
			Success: false,
			Error:   "Admin access required",
		})
		return
	}

	id := c.Param("id")

	var req models.UpdateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid request: " + err.Error(),
		})
		return
	}

	updateData := map[string]interface{}{
		"updated_at": time.Now().Format(time.RFC3339),
	}

	if req.Title != "" {
		updateData["title"] = req.Title
		updateData["slug"] = generateSlug(req.Title)
	}
	if req.Content != "" {
		updateData["content"] = req.Content
	}
	if req.Excerpt != "" {
		updateData["excerpt"] = req.Excerpt
	}
	if req.FeaturedImageURL != "" {
		updateData["featured_image_url"] = req.FeaturedImageURL
	}
	if req.Category != "" {
		updateData["category"] = req.Category
	}
	if req.Status != "" {
		updateData["status"] = req.Status
		if req.Status == "published" {
			updateData["published_at"] = time.Now().Format(time.RFC3339)
		}
	}

	_, err := h.supabase.Table("articles").
		Select("*").
		Eq("id", id).
		Update(updateData)

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to update article",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Article updated successfully",
	})
}

// DeleteArticle deletes an article (admin only)
func (h *ArticleHandler) DeleteArticle(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{
			Success: false,
			Error:   "Admin access required",
		})
		return
	}

	id := c.Param("id")

	_, err := h.supabase.Table("articles").Select("*").Eq("id", id).Delete()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to delete article",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "Article deleted successfully",
	})
}

// GetCategories returns list of article categories
func (h *ArticleHandler) GetCategories(c *gin.Context) {
	result, _, err := h.supabase.Table("articles").
		Select("category").
		Execute()

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to fetch categories",
		})
		return
	}

	var categories []map[string]interface{}
	json.Unmarshal(result, &categories)

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    categories,
	})
}

// Helper to generate slug
func generateSlug(title string) string {
	slug := strings.ToLower(title)
	slug = strings.ReplaceAll(slug, " ", "-")
	// Remove special characters
	var result strings.Builder
	for _, c := range slug {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' {
			result.WriteRune(c)
		}
	}
	return result.String()
}
