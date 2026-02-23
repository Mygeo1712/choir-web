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
	"github.com/google/uuid"
)

// AuditionHandler handles audition endpoints
type AuditionHandler struct {
	supabase *shared.SupabaseClient
	auth     *shared.SupabaseAuth
	cfg      *config.Config
}

// NewAuditionHandler creates a new audition handler
func NewAuditionHandler(supabase *shared.SupabaseClient, auth *shared.SupabaseAuth, cfg *config.Config) *AuditionHandler {
	return &AuditionHandler{supabase: supabase, auth: auth, cfg: cfg}
}

// GetPassedCandidates returns passed candidates (public)
func (h *AuditionHandler) GetPassedCandidates(c *gin.Context) {
	result, _, _ := h.supabase.Table("audition_candidates").
		Select("*").
		Eq("status", "passed").
		Execute()
	var candidates []models.AuditionCandidate
	json.Unmarshal(result, &candidates)
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: candidates})
}

// GetCandidates returns all candidates (admin)
func (h *AuditionHandler) GetCandidates(c *gin.Context) {
	result, _, err := h.supabase.Table("audition_candidates").Select("*").Execute()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed"})
		return
	}
	var candidates []models.AuditionCandidate
	json.Unmarshal(result, &candidates)
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: candidates})
}

// CreateCandidate creates candidate (admin)
func (h *AuditionHandler) CreateCandidate(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin only"})
		return
	}
	var req models.CreateCandidateRequest
	c.ShouldBindJSON(&req)
	candidate := models.AuditionCandidate{
		ID:        uuid.New().String(),
		FullName:  req.FullName,
		Email:     req.Email,
		Phone:     req.Phone,
		VoiceType: req.VoiceType,
		Status:    "pending",
		CreatedAt: time.Now(),
	}
	_, err := h.supabase.Table("audition_candidates").Insert(candidate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed"})
		return
	}
	c.JSON(http.StatusCreated, models.APIResponse{Success: true, Data: candidate})
}

// UpdateCandidateStatus updates candidate status (admin)
func (h *AuditionHandler) UpdateCandidateStatus(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin only"})
		return
	}
	id := c.Param("id")
	var req struct{ Status string }
	c.ShouldBindJSON(&req)
	updateData := map[string]interface{}{"status": req.Status}
	_, err := h.supabase.Table("audition_candidates").Select("*").Eq("id", id).Update(updateData)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed"})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Status updated"})
}

// DeleteCandidate deletes candidate (admin)
func (h *AuditionHandler) DeleteCandidate(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin only"})
		return
	}
	id := c.Param("id")
	_, err := h.supabase.Table("audition_candidates").Select("*").Eq("id", id).Delete()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed"})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Deleted"})
}

// GenerateToken generates activation token (admin)
func (h *AuditionHandler) GenerateToken(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin only"})
		return
	}
	var req struct{ CandidateID string }
	c.ShouldBindJSON(&req)
	token := uuid.New().String()
	activationToken := models.ActivationToken{
		ID:          uuid.New().String(),
		Token:       token,
		CandidateID: req.CandidateID,
		Email:       "",
		IsUsed:      false,
		ExpiresAt:   time.Now().Add(24 * time.Hour * 7),
		CreatedAt:   time.Now(),
	}
	_, err := h.supabase.Table("activation_tokens").Insert(activationToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed"})
		return
	}
	c.JSON(http.StatusCreated, models.APIResponse{Success: true, Data: map[string]string{"token": token}})
}

// GetTokenStatus gets token status (admin)
func (h *AuditionHandler) GetTokenStatus(c *gin.Context) {
	result, _, _ := h.supabase.Table("activation_tokens").Select("*").Execute()
	var tokens []models.ActivationToken
	json.Unmarshal(result, &tokens)
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: tokens})
}
