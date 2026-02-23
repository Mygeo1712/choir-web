package handlers

import (
	"choir-web/internal/middleware"
	"choir-web/internal/models"
	"choir-web/internal/shared"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// GalleryHandler handles gallery endpoints
type GalleryHandler struct {
	supabase *shared.SupabaseClient
}

// NewGalleryHandler creates a new gallery handler
func NewGalleryHandler(supabase *shared.SupabaseClient) *GalleryHandler {
	return &GalleryHandler{supabase: supabase}
}

// GetGallery returns gallery items
func (h *GalleryHandler) GetGallery(c *gin.Context) {
	category := c.Query("category")
	query := h.supabase.Table("gallery").Select("*").Order("created_at", true)
	if category != "" {
		query.Eq("category", category)
	}
	result, _, err := query.Execute()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed"})
		return
	}
	var items []models.Gallery
	json.Unmarshal(result, &items)
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: items})
}

// CreateGallery creates gallery item (admin)
func (h *GalleryHandler) CreateGallery(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin only"})
		return
	}
	var req models.CreateGalleryRequest
	c.ShouldBindJSON(&req)
	userID := middleware.GetUserID(c)
	item := models.Gallery{
		ID:           uuid.New().String(),
		Title:        req.Title,
		Description:  req.Description,
		FileURL:      req.FileURL,
		FileType:     req.FileType,
		ThumbnailURL: req.ThumbnailURL,
		Category:     req.Category,
		UploadedBy:   userID,
		CreatedAt:    time.Now(),
	}
	_, err := h.supabase.Table("gallery").Insert(item)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed"})
		return
	}
	c.JSON(http.StatusCreated, models.APIResponse{Success: true, Data: item})
}

// DeleteGallery deletes gallery item (admin)
func (h *GalleryHandler) DeleteGallery(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin only"})
		return
	}
	id := c.Param("id")
	_, err := h.supabase.Table("gallery").Select("*").Eq("id", id).Delete()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed"})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Deleted"})
}

// LearningHubHandler handles learning hub endpoints
type LearningHubHandler struct {
	supabase *shared.SupabaseClient
}

// NewLearningHubHandler creates a new learning hub handler
func NewLearningHubHandler(supabase *shared.SupabaseClient) *LearningHubHandler {
	return &LearningHubHandler{supabase: supabase}
}

// GetPartitures returns partitures
func (h *LearningHubHandler) GetPartitures(c *gin.Context) {
	voiceCategory := c.Query("voice_category")
	query := h.supabase.Table("partitures").Select("*")
	if voiceCategory != "" {
		query.Eq("voice_category", voiceCategory)
	}
	result, _, _ := query.Execute()
	var partitures []models.Partiture
	json.Unmarshal(result, &partitures)
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: partitures})
}

// CreatePartiture creates partiture (admin)
func (h *LearningHubHandler) CreatePartiture(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin only"})
		return
	}
	var req struct {
		Title         string `json:"title"`
		Description   string `json:"description"`
		FileURL       string `json:"file_url"`
		VoiceCategory string `json:"voice_category"`
		Composer      string `json:"composer"`
	}
	c.ShouldBindJSON(&req)
	userID := middleware.GetUserID(c)
	item := models.Partiture{
		ID:            uuid.New().String(),
		Title:         req.Title,
		Description:   req.Description,
		FileURL:       req.FileURL,
		VoiceCategory: req.VoiceCategory,
		Composer:      req.Composer,
		UploadedBy:    userID,
		CreatedAt:     time.Now(),
	}
	h.supabase.Table("partitures").Insert(item)
	c.JSON(http.StatusCreated, models.APIResponse{Success: true, Data: item})
}

// DeletePartiture deletes partiture (admin)
func (h *LearningHubHandler) DeletePartiture(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin only"})
		return
	}
	id := c.Param("id")
	h.supabase.Table("partitures").Select("*").Eq("id", id).Delete()
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Deleted"})
}

// GetPracticeAudios returns practice audios
func (h *LearningHubHandler) GetPracticeAudios(c *gin.Context) {
	result, _, _ := h.supabase.Table("practice_audios").Select("*").Execute()
	var audios []models.PracticeAudio
	json.Unmarshal(result, &audios)
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: audios})
}

// CreatePracticeAudio creates practice audio (admin)
func (h *LearningHubHandler) CreatePracticeAudio(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin only"})
		return
	}
	var req struct {
		Title           string `json:"title"`
		Description     string `json:"description"`
		FileURL         string `json:"file_url"`
		VoiceCategory   string `json:"voice_category"`
		DurationSeconds int    `json:"duration_seconds"`
	}
	c.ShouldBindJSON(&req)
	userID := middleware.GetUserID(c)
	item := models.PracticeAudio{
		ID:            uuid.New().String(),
		Title:         req.Title,
		Description:   req.Description,
		FileURL:       req.FileURL,
		VoiceCategory: req.VoiceCategory,
		UploadedBy:    userID,
		CreatedAt:     time.Now(),
	}
	h.supabase.Table("practice_audios").Insert(item)
	c.JSON(http.StatusCreated, models.APIResponse{Success: true, Data: item})
}

// DeletePracticeAudio deletes practice audio (admin)
func (h *LearningHubHandler) DeletePracticeAudio(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin only"})
		return
	}
	id := c.Param("id")
	h.supabase.Table("practice_audios").Select("*").Eq("id", id).Delete()
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Deleted"})
}
