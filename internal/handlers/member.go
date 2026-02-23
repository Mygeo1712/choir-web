package handlers

import (
	"choir-web/internal/middleware"
	"choir-web/internal/models"
	"choir-web/internal/shared"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// MemberHandler handles member endpoints
type MemberHandler struct {
	supabase *shared.SupabaseClient
}

// NewMemberHandler creates a new member handler
func NewMemberHandler(supabase *shared.SupabaseClient) *MemberHandler {
	return &MemberHandler{supabase: supabase}
}

// GetProfile returns member profile
func (h *MemberHandler) GetProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	result, _, err := h.supabase.Table("members").
		Select("*").
		Eq("user_id", userID).
		Execute()
	if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{Success: false, Error: "Profile not found"})
		return
	}
	var members []models.Member
	json.Unmarshal(result, &members)
	if len(members) == 0 {
		c.JSON(http.StatusNotFound, models.APIResponse{Success: false, Error: "Profile not found"})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: members[0]})
}

// UpdateProfile updates member profile
func (h *MemberHandler) UpdateProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: err.Error()})
		return
	}
	req["updated_at"] = time.Now().Format(time.RFC3339)
	_, err := h.supabase.Table("members").Select("*").Eq("user_id", userID).Update(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to update"})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Profile updated"})
}

// GetMemberActivity returns member activity
func (h *MemberHandler) GetMemberActivity(c *gin.Context) {
	userID := middleware.GetUserID(c)
	result, _, _ := h.supabase.Table("attendance").Select("*").Eq("member_id", userID).Execute()
	var attendance []models.Attendance
	json.Unmarshal(result, &attendance)
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: attendance})
}

// GetAllMembers returns all members (admin)
func (h *MemberHandler) GetAllMembers(c *gin.Context) {
	result, _, err := h.supabase.Table("members").Select("*").Execute()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to fetch"})
		return
	}
	var members []models.Member
	json.Unmarshal(result, &members)
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: members})
}

// GetMemberByID returns member by ID (admin)
func (h *MemberHandler) GetMemberByID(c *gin.Context) {
	id := c.Param("id")
	result, _, err := h.supabase.Table("members").Select("*").Eq("id", id).Execute()
	if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{Success: false, Error: "Not found"})
		return
	}
	var members []models.Member
	json.Unmarshal(result, &members)
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: members[0]})
}

// UpdateMemberRole updates member role (admin)
func (h *MemberHandler) UpdateMemberRole(c *gin.Context) {
	id := c.Param("id")
	var req struct{ Role string }
	c.ShouldBindJSON(&req)
	updateData := map[string]interface{}{"role": req.Role}
	_, err := h.supabase.Table("members").Select("*").Eq("id", id).Update(updateData)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed"})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Role updated"})
}

// DeactivateMember deactivates member (admin)
func (h *MemberHandler) DeactivateMember(c *gin.Context) {
	id := c.Param("id")
	updateData := map[string]interface{}{"is_active": false}
	_, err := h.supabase.Table("members").Select("*").Eq("id", id).Update(updateData)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed"})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Member deactivated"})
}
