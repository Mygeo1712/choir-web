package handlers

import (
	"choir-web/internal/middleware"
	"choir-web/internal/models"
	"choir-web/internal/shared"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// EventHandler handles event endpoints
type EventHandler struct {
	supabase *shared.SupabaseClient
}

// NewEventHandler creates a new event handler
func NewEventHandler(supabase *shared.SupabaseClient) *EventHandler {
	return &EventHandler{supabase: supabase}
}

// GetEvents returns list of events (public)
func (h *EventHandler) GetEvents(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	eventType := c.Query("type")

	offset := (page - 1) * pageSize

	query := h.supabase.Table("events").
		Select("*").
		Eq("is_published", "true").
		Order("event_date", false).
		Range(offset, offset+pageSize-1)

	if eventType != "" {
		query.Eq("event_type", eventType)
	}

	result, _, err := query.Execute()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to fetch events"})
		return
	}

	var events []models.Event
	json.Unmarshal(result, &events)

	c.JSON(http.StatusOK, models.PaginatedResponse{
		Success:    true,
		Data:       events,
		TotalCount: len(events),
		Page:       page,
		PageSize:   pageSize,
	})
}

// GetUpcomingEvent returns next upcoming event
func (h *EventHandler) GetUpcomingEvent(c *gin.Context) {
	result, _, err := h.supabase.Table("events").
		Select("*").
		Eq("is_published", "true").
		Order("event_date", false).
		Range(0, 0).
		Execute()

	if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{Success: false, Error: "No upcoming event"})
		return
	}

	var events []models.Event
	json.Unmarshal(result, &events)

	if len(events) == 0 {
		c.JSON(http.StatusNotFound, models.APIResponse{Success: false, Error: "No upcoming event"})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: events[0]})
}

// GetEvent returns single event
func (h *EventHandler) GetEvent(c *gin.Context) {
	id := c.Param("id")

	result, _, err := h.supabase.Table("events").
		Select("*").
		Eq("id", id).
		Execute()

	if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{Success: false, Error: "Event not found"})
		return
	}

	var events []models.Event
	json.Unmarshal(result, &events)

	if len(events) == 0 {
		c.JSON(http.StatusNotFound, models.APIResponse{Success: false, Error: "Event not found"})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: events[0]})
}

// GetAuditionInfo returns audition event info
func (h *EventHandler) GetAuditionInfo(c *gin.Context) {
	result, _, err := h.supabase.Table("events").
		Select("*").
		Eq("event_type", "audition").
		Eq("is_published", "true").
		Execute()

	if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{Success: false, Error: "No audition info"})
		return
	}

	var events []models.Event
	json.Unmarshal(result, &events)

	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: events})
}

// CreateEvent creates a new event (admin only)
func (h *EventHandler) CreateEvent(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin access required"})
		return
	}

	var req models.CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: err.Error()})
		return
	}

	userID := middleware.GetUserID(c)
	event := models.Event{
		ID:           uuid.New().String(),
		Title:        req.Title,
		Description:  req.Description,
		EventDate:    time.Now(),
		EndDate:      time.Now(),
		Location:     req.Location,
		LocationLink: req.LocationLink,
		EventType:    req.EventType,
		IsPublished:  req.IsPublished,
		CreatedBy:    userID,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	_, err := h.supabase.Table("events").Insert(event)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to create event"})
		return
	}

	c.JSON(http.StatusCreated, models.APIResponse{Success: true, Data: event})
}

// UpdateEvent updates an event (admin only)
func (h *EventHandler) UpdateEvent(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin access required"})
		return
	}

	id := c.Param("id")
	var req models.UpdateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{Success: false, Error: err.Error()})
		return
	}

	updateData := map[string]interface{}{"updated_at": time.Now().Format(time.RFC3339)}
	if req.Title != "" {
		updateData["title"] = req.Title
	}
	if req.Description != "" {
		updateData["description"] = req.Description
	}
	if req.EventDate != "" {
		updateData["event_date"] = req.EventDate
	}
	if req.Location != "" {
		updateData["location"] = req.Location
	}
	if req.LocationLink != "" {
		updateData["location_link"] = req.LocationLink
	}
	if req.EventType != "" {
		updateData["event_type"] = req.EventType
	}
	updateData["is_published"] = req.IsPublished

	_, err := h.supabase.Table("events").Select("*").Eq("id", id).Update(updateData)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to update event"})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Event updated successfully"})
}

// DeleteEvent deletes an event (admin only)
func (h *EventHandler) DeleteEvent(c *gin.Context) {
	if !middleware.IsAdmin(c) {
		c.JSON(http.StatusForbidden, models.APIResponse{Success: false, Error: "Admin access required"})
		return
	}

	id := c.Param("id")
	_, err := h.supabase.Table("events").Select("*").Eq("id", id).Delete()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{Success: false, Error: "Failed to delete event"})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "Event deleted successfully"})
}
