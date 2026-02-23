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

// FAQHandler handles FAQ endpoints
type FAQHandler struct {
	supabase *shared.SupabaseClient
}

// NewFAQHandler creates a new FAQ handler
func NewFAQHandler(supabase *shared.SupabaseClient) *FAQHandler {
	return &FAQHandler{supabase: supabase}
}

// GetFAQs returns FAQs
func (h *FAQHandler) GetFAQs(c *gin.Context) {
	category := c.Query("category")
	query := h.supabase.Table("faqs").Select("*").Eq("is_active", "true")
	if category != "" {
		query.Eq("category", category)
	} else {
		query.Eq("category", "public")
	}
	result, _, err := query.Execute()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed"})
		return
	}
	var faqs []models.FAQ
	json.Unmarshal(result, &faqs)
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: faqs})
}

// GetAllFAQs returns all FAQs (admin)
func (h *FAQHandler) GetAllFAQs(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin only"})
		return
	}
	result, _, _ := h.supabase.Table("faqs").Select("*").Execute()
	var faqs []models.FAQ
	json.Unmarshal(result, &faqs)
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: faqs})
}

// CreateFAQ creates FAQ (admin)
func (h *FAQHandler) CreateFAQ(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin only"})
		return
	}
	var req models.CreateFAQRequest
	c.ShouldBindJSON(&req)
	faq := models.FAQ{
		ID:        uuid.New().String(),
		Question:  req.Question,
		Answer:    req.Answer,
		Category:  req.Category,
		IsActive:  true,
		CreatedAt: time.Now(),
	}
	h.supabase.Table("faqs").Insert(faq)
	c.JSON(http.StatusCreated, models.APIResponse{Success: true, Data: faq})
}

// UpdateFAQ updates FAQ (admin)
func (h *FAQHandler) UpdateFAQ(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin only"})
		return
	}
	id := c.Param("id")
	var req models.UpdateFAQRequest
	c.ShouldBindJSON(&req)
	updateData := map[string]interface{}{}
	if req.Question != "" {
		updateData["question"] = req.Question
	}
	if req.Answer != "" {
		updateData["answer"] = req.Answer
	}
	if req.Category != "" {
		updateData["category"] = req.Category
	}
	updateData["is_active"] = req.IsActive
	h.supabase.Table("faqs").Select("*").Eq("id", id).Update(updateData)
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Updated"})
}

// DeleteFAQ deletes FAQ (admin)
func (h *FAQHandler) DeleteFAQ(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin only"})
		return
	}
	id := c.Param("id")
	h.supabase.Table("faqs").Select("*").Eq("id", id).Delete()
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Deleted"})
}

// OrgInfoHandler handles organization info endpoints
type OrgInfoHandler struct {
	supabase *shared.SupabaseClient
}

// NewOrgInfoHandler creates a new org info handler
func NewOrgInfoHandler(supabase *shared.SupabaseClient) *OrgInfoHandler {
	return &OrgInfoHandler{supabase: supabase}
}

// GetOrgInfo returns organization info
func (h *OrgInfoHandler) GetOrgInfo(c *gin.Context) {
	result, _, err := h.supabase.Table("organization_info").Select("*").Execute()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed"})
		return
	}
	var info []models.OrganizationInfo
	json.Unmarshal(result, &info)
	infoMap := make(map[string]string)
	for _, item := range info {
		infoMap[item.KeyName] = item.ValueText
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: infoMap})
}

// UpdateOrgInfo updates org info (admin)
func (h *OrgInfoHandler) UpdateOrgInfo(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin only"})
		return
	}
	var req models.UpdateOrgInfoRequest
	c.ShouldBindJSON(&req)
	updateData := map[string]interface{}{
		"value_text": req.ValueText,
		"updated_at": time.Now().Format(time.RFC3339),
	}
	_, err := h.supabase.Table("organization_info").Select("*").Eq("key_name", req.KeyName).Update(updateData)
	if err != nil {
		// Insert new
		newInfo := models.OrganizationInfo{
			ID:        uuid.New().String(),
			KeyName:   req.KeyName,
			ValueText: req.ValueText,
			UpdatedAt: time.Now(),
		}
		h.supabase.Table("organization_info").Insert(newInfo)
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Updated"})
}

// GetDashboardStats returns dashboard stats (admin)
func (h *OrgInfoHandler) GetDashboardStats(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin only"})
		return
	}
	membersResult, _, _ := h.supabase.Table("members").Select("*").Execute()
	var members []models.Member
	json.Unmarshal(membersResult, &members)

	activeResult, _, _ := h.supabase.Table("members").Select("*").Eq("is_active", "true").Execute()
	var activeMembers []models.Member
	json.Unmarshal(activeResult, &activeMembers)

	pendingResult, _, _ := h.supabase.Table("activation_tokens").Select("*").Eq("is_used", "false").Execute()
	var pendingTokens []models.ActivationToken
	json.Unmarshal(pendingResult, &pendingTokens)

	eventsResult, _, _ := h.supabase.Table("events").Select("*").Execute()
	var events []models.Event
	json.Unmarshal(eventsResult, &events)

	currentMonth := time.Now().Format("2006-01")
	paymentsResult, _, _ := h.supabase.Table("payments").Select("*").Eq("month", currentMonth).Eq("status", "verified").Execute()

	var payments []models.Payment
	json.Unmarshal(paymentsResult, &payments)
	var totalBalance float64
	for _, p := range payments {
		totalBalance += p.Amount
	}

	stats := models.MemberStats{
		TotalMembers:      len(members),
		ActiveMembers:     len(activeMembers),
		PendingActivation: len(pendingTokens),
		TotalEvents:       len(events),
		TotalBalance:      totalBalance,
	}

	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: stats})
}
