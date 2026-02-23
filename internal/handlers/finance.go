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

// PaymentHandler handles payment endpoints
type PaymentHandler struct {
	supabase *shared.SupabaseClient
}

// NewPaymentHandler creates a new payment handler
func NewPaymentHandler(supabase *shared.SupabaseClient) *PaymentHandler {
	return &PaymentHandler{supabase: supabase}
}

// GetMyPayments returns member payments
func (h *PaymentHandler) GetMyPayments(c *gin.Context) {
	userID := middleware.GetUserID(c)
	result, _, _ := h.supabase.Table("members").Select("*").Eq("user_id", userID).Execute()
	var members []models.Member
	json.Unmarshal(result, &members)
	if len(members) == 0 {
		c.JSON(http.StatusNotFound, models.APIResponse{Success: false, Error: "Member not found"})
		return
	}
	memberID := members[0].ID
	payments, _, _ := h.supabase.Table("payments").Select("*").Eq("member_id", memberID).Execute()
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: payments})
}

// GetAllPayments returns all payments (admin)
func (h *PaymentHandler) GetAllPayments(c *gin.Context) {
	result, _, _ := h.supabase.Table("payments").Select("*").Execute()
	var payments []models.Payment
	json.Unmarshal(result, &payments)
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: payments})
}

// RecordPayment records payment (admin)
func (h *PaymentHandler) RecordPayment(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin only"})
		return
	}
	var req struct {
		MemberID      string  `json:"member_id"`
		Amount        float64 `json:"amount"`
		Month         string  `json:"month"`
		PaymentDate   string  `json:"payment_date"`
		PaymentMethod string  `json:"payment_method"`
		Status        string  `json:"status"`
		Notes         string  `json:"notes"`
	}
	c.ShouldBindJSON(&req)
	payment := models.Payment{
		ID:            uuid.New().String(),
		MemberID:      req.MemberID,
		Amount:        req.Amount,
		Month:         req.Month,
		PaymentDate:   time.Now(),
		PaymentMethod: req.PaymentMethod,
		Status:        req.Status,
		Notes:         req.Notes,
		CreatedAt:     time.Now(),
	}
	h.supabase.Table("payments").Insert(payment)
	c.JSON(http.StatusCreated, models.APIResponse{Success: true, Data: payment})
}

// UpdatePaymentStatus updates payment status (admin)
func (h *PaymentHandler) UpdatePaymentStatus(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin only"})
		return
	}
	id := c.Param("id")
	var req struct{ Status string }
	c.ShouldBindJSON(&req)
	updateData := map[string]interface{}{"status": req.Status}
	h.supabase.Table("payments").Select("*").Eq("id", id).Update(updateData)
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Status updated"})
}

// AttendanceHandler handles attendance endpoints
type AttendanceHandler struct {
	supabase *shared.SupabaseClient
}

// NewAttendanceHandler creates a new attendance handler
func NewAttendanceHandler(supabase *shared.SupabaseClient) *AttendanceHandler {
	return &AttendanceHandler{supabase: supabase}
}

// RecordAttendance records attendance
func (h *AttendanceHandler) RecordAttendance(c *gin.Context) {
	userID := middleware.GetUserID(c)
	result, _, _ := h.supabase.Table("members").Select("id").Eq("user_id", userID).Execute()
	var members []models.Member
	json.Unmarshal(result, &members)
	if len(members) == 0 {
		c.JSON(http.StatusNotFound, models.APIResponse{Success: false, Error: "Member not found"})
		return
	}
	var req struct {
		EventID string `json:"event_id"`
		Status  string `json:"status"`
	}
	c.ShouldBindJSON(&req)
	attendance := models.Attendance{
		ID:          uuid.New().String(),
		MemberID:    members[0].ID,
		EventID:     req.EventID,
		Status:      req.Status,
		CheckInTime: time.Now(),
		CreatedAt:   time.Now(),
	}
	h.supabase.Table("attendance").Insert(attendance)
	c.JSON(http.StatusCreated, models.APIResponse{Success: true, Data: attendance})
}

// GetAttendance returns member attendance
func (h *AttendanceHandler) GetAttendance(c *gin.Context) {
	userID := middleware.GetUserID(c)
	result, _, _ := h.supabase.Table("members").Select("id").Eq("user_id", userID).Execute()
	var members []models.Member
	json.Unmarshal(result, &members)
	if len(members) == 0 {
		c.JSON(http.StatusNotFound, models.APIResponse{Success: false, Error: "Member not found"})
		return
	}
	attendance, _, _ := h.supabase.Table("attendance").Select("*").Eq("member_id", members[0].ID).Execute()
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: attendance})
}

// GetAllAttendance returns all attendance (admin)
func (h *AttendanceHandler) GetAllAttendance(c *gin.Context) {
	result, _, _ := h.supabase.Table("attendance").Select("*").Execute()
	var attendance []models.Attendance
	json.Unmarshal(result, &attendance)
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: attendance})
}
