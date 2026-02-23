package models

import (
	"time"
)

// Member represents a choir member
type Member struct {
	ID              string    `json:"id"`
	UserID          string    `json:"user_id"`
	FullName        string    `json:"full_name"`
	Email           string    `json:"email"`
	Phone           string    `json:"phone"`
	VoiceType       string    `json:"voice_type"`
	StudyProgram    string    `json:"study_program"`
	MemberNumber    string    `json:"member_number"`
	JoinDate        time.Time `json:"join_date"`
	IsActive        bool      `json:"is_active"`
	Role            string    `json:"role"`
	ProfilePhotoURL string    `json:"profile_photo_url"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// Article represents a news/article
type Article struct {
	ID               string    `json:"id"`
	Title            string    `json:"title"`
	Slug             string    `json:"slug"`
	Content          string    `json:"content"`
	Excerpt          string    `json:"excerpt"`
	FeaturedImageURL string    `json:"featured_image_url"`
	AuthorID         string    `json:"author_id"`
	Category         string    `json:"category"`
	Status           string    `json:"status"`
	PublishedAt      time.Time `json:"published_at"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// Event represents an event/schedule
type Event struct {
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	EventDate    time.Time `json:"event_date"`
	EndDate      time.Time `json:"end_date"`
	Location     string    `json:"location"`
	LocationLink string    `json:"location_link"`
	EventType    string    `json:"event_type"`
	IsPublished  bool      `json:"is_published"`
	CreatedBy    string    `json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Gallery represents a gallery item
type Gallery struct {
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	FileURL      string    `json:"file_url"`
	FileType     string    `json:"file_type"`
	ThumbnailURL string    `json:"thumbnail_url"`
	Category     string    `json:"category"`
	UploadedBy   string    `json:"uploaded_by"`
	CreatedAt    time.Time `json:"created_at"`
}

// AuditionCandidate represents an audition candidate
type AuditionCandidate struct {
	ID        string    `json:"id"`
	FullName  string    `json:"full_name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	VoiceType string    `json:"voice_type"`
	Status    string    `json:"status"`
	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ActivationToken represents an activation token
type ActivationToken struct {
	ID          string    `json:"id"`
	Token       string    `json:"token"`
	CandidateID string    `json:"candidate_id"`
	Email       string    `json:"email"`
	IsUsed      bool      `json:"is_used"`
	UsedAt      time.Time `json:"used_at"`
	ExpiresAt   time.Time `json:"expires_at"`
	CreatedAt   time.Time `json:"created_at"`
}

// Attendance represents an attendance record
type Attendance struct {
	ID          string    `json:"id"`
	MemberID    string    `json:"member_id"`
	EventID     string    `json:"event_id"`
	Status      string    `json:"status"`
	CheckInTime time.Time `json:"check_in_time"`
	CreatedAt   time.Time `json:"created_at"`
}

// Payment represents a payment/dues record
type Payment struct {
	ID            string    `json:"id"`
	MemberID      string    `json:"member_id"`
	Amount        float64   `json:"amount"`
	Month         string    `json:"month"`
	PaymentDate   time.Time `json:"payment_date"`
	PaymentMethod string    `json:"payment_method"`
	Status        string    `json:"status"`
	Notes         string    `json:"notes"`
	CreatedAt     time.Time `json:"created_at"`
}

// Partiture represents a musical score
type Partiture struct {
	ID            string    `json:"id"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	FileURL       string    `json:"file_url"`
	VoiceCategory string    `json:"voice_category"`
	Composer      string    `json:"composer"`
	UploadedBy    string    `json:"uploaded_by"`
	CreatedAt     time.Time `json:"created_at"`
}

// PracticeAudio represents a practice audio/video
type PracticeAudio struct {
	ID            string    `json:"id"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	FileURL       string    `json:"file_url"`
	VoiceCategory string    `json:"voice_category"`
	DurationSecs  int       `json:"duration_seconds"`
	UploadedBy    string    `json:"uploaded_by"`
	CreatedAt     time.Time `json:"created_at"`
}

// OrganizationInfo represents organization information
type OrganizationInfo struct {
	ID        string    `json:"id"`
	KeyName   string    `json:"key_name"`
	ValueText string    `json:"value_text"`
	UpdatedAt time.Time `json:"updated_at"`
}

// FAQ represents a frequently asked question
type FAQ struct {
	ID        string    `json:"id"`
	Question  string    `json:"question"`
	Answer    string    `json:"answer"`
	Category  string    `json:"category"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

// MemberStats represents member statistics for dashboard
type MemberStats struct {
	TotalMembers      int     `json:"total_members"`
	ActiveMembers     int     `json:"active_members"`
	PendingActivation int     `json:"pending_activation"`
	TotalEvents       int     `json:"total_events"`
	UpcomingEvent     *Event  `json:"upcoming_event,omitempty"`
	TotalBalance      float64 `json:"total_balance"`
}
