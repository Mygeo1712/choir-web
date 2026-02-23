package models

// Auth Requests/Responses
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginResponse struct {
	Token     string  `json:"token"`
	User      *Member `json:"user"`
	ExpiresAt int64   `json:"expires_at"`
}

type RegisterRequest struct {
	Token        string `json:"token" binding:"required"`
	FullName     string `json:"full_name" binding:"required"`
	Email        string `json:"email" binding:"required,email"`
	Password     string `json:"password" binding:"required,min=6"`
	VoiceType    string `json:"voice_type"`
	StudyProgram string `json:"study_program"`
}

type RegisterResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type ActivateTokenRequest struct {
	Token string `json:"token" binding:"required"`
}

type ActivateTokenResponse struct {
	Valid         bool   `json:"valid"`
	Email         string `json:"email,omitempty"`
	CandidateName string `json:"candidate_name,omitempty"`
	Message       string `json:"message"`
}

// Member Requests
type UpdateProfileRequest struct {
	FullName        string `json:"full_name"`
	Phone           string `json:"phone"`
	VoiceType       string `json:"voice_type"`
	StudyProgram    string `json:"study_program"`
	ProfilePhotoURL string `json:"profile_photo_url"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

// Article Requests
type CreateArticleRequest struct {
	Title            string `json:"title" binding:"required"`
	Content          string `json:"content"`
	Excerpt          string `json:"excerpt"`
	FeaturedImageURL string `json:"featured_image_url"`
	Category         string `json:"category"`
	Status           string `json:"status"`
}

type UpdateArticleRequest struct {
	Title            string `json:"title"`
	Content          string `json:"content"`
	Excerpt          string `json:"excerpt"`
	FeaturedImageURL string `json:"featured_image_url"`
	Category         string `json:"category"`
	Status           string `json:"status"`
}

// Event Requests
type CreateEventRequest struct {
	Title        string `json:"title" binding:"required"`
	Description  string `json:"description"`
	EventDate    string `json:"event_date" binding:"required"`
	EndDate      string `json:"end_date"`
	Location     string `json:"location"`
	LocationLink string `json:"location_link"`
	EventType    string `json:"event_type"`
	IsPublished  bool   `json:"is_published"`
}

type UpdateEventRequest struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	EventDate    string `json:"event_date"`
	EndDate      string `json:"end_date"`
	Location     string `json:"location"`
	LocationLink string `json:"location_link"`
	EventType    string `json:"event_type"`
	IsPublished  bool   `json:"is_published"`
}

// Gallery Requests
type CreateGalleryRequest struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	FileURL      string `json:"file_url" binding:"required"`
	FileType     string `json:"file_type"`
	ThumbnailURL string `json:"thumbnail_url"`
	Category     string `json:"category"`
}

// Audition Candidate Requests
type CreateCandidateRequest struct {
	FullName  string `json:"full_name" binding:"required"`
	Email     string `json:"email" binding:"required,email"`
	Phone     string `json:"phone" binding:"required"`
	VoiceType string `json:"voice_type"`
	Notes     string `json:"notes"`
}

type UpdateCandidateStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=pending passed rejected"`
	Notes  string `json:"notes"`
}

// Generate Token Request
type GenerateTokenRequest struct {
	CandidateID string `json:"candidate_id" binding:"required"`
	SendMethod  string `json:"send_method"` // email, whatsapp
}

type GenerateTokenResponse struct {
	Token  string `json:"token"`
	SentTo string `json:"sent_to"`
}

// Attendance Requests
type RecordAttendanceRequest struct {
	EventID string `json:"event_id" binding:"required"`
	Status  string `json:"status" binding:"required,oneof=present absent excuse"`
}

// Payment Requests
type RecordPaymentRequest struct {
	MemberID      string  `json:"member_id" binding:"required"`
	Amount        float64 `json:"amount" binding:"required"`
	Month         string  `json:"month" binding:"required"`
	PaymentDate   string  `json:"payment_date" binding:"required"`
	PaymentMethod string  `json:"payment_method"`
	Status        string  `json:"status" binding:"required,oneof=pending verified rejected"`
	Notes         string  `json:"notes"`
}

// Partiture Requests
type CreatePartitureRequest struct {
	Title         string `json:"title" binding:"required"`
	Description   string `json:"description"`
	FileURL       string `json:"file_url" binding:"required"`
	VoiceCategory string `json:"voice_category"`
	Composer      string `json:"composer"`
}

// Practice Audio Requests
type CreatePracticeAudioRequest struct {
	Title         string `json:"title" binding:"required"`
	Description   string `json:"description"`
	FileURL       string `json:"file_url" binding:"required"`
	VoiceCategory string `json:"voice_category"`
	DurationSecs  int    `json:"duration_seconds"`
}

// FAQ Requests
type CreateFAQRequest struct {
	Question string `json:"question" binding:"required"`
	Answer   string `json:"answer" binding:"required"`
	Category string `json:"category"`
}

type UpdateFAQRequest struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
	Category string `json:"category"`
	IsActive bool   `json:"is_active"`
}

// Organization Info Requests
type UpdateOrgInfoRequest struct {
	KeyName   string `json:"key_name" binding:"required"`
	ValueText string `json:"value_text"`
}

// Publish Announcement Request
type PublishAnnouncementRequest struct {
	Publish bool `json:"publish"`
}

// API Response
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

type PaginatedResponse struct {
	Success    bool        `json:"success"`
	Data       interface{} `json:"data"`
	TotalCount int         `json:"total_count"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
}
