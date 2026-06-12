package api

const (
	LicenseStatusActive   = "active"
	LicenseStatusRedeemed = "redeemed"
	LicenseStatusRevoked  = "revoked"
)

type UnifiedGenerateRequest struct {
	Type   string                 `json:"type" binding:"required,oneof=image video ecommerce"`
	Model  string                 `json:"model"`
	Prompt string                 `json:"prompt"`
	Images []string               `json:"images"`
	Mask   string                 `json:"mask"`
	Params map[string]interface{} `json:"params"`
}

type CreateGenerationRequest struct {
	Type            string                 `json:"type"`
	Prompt          string                 `json:"prompt"`
	ReferenceImages []string               `json:"reference_images"`
	Params          map[string]interface{} `json:"params"`
	Images          []string               `json:"images"`
	VideoURL        string                 `json:"video_url"`
	Status          string                 `json:"status"`
	CreditsCost     int                    `json:"credits_cost"`
	ErrorMsg        string                 `json:"error_msg"`
	TaskID          *string                `json:"task_id"`
}

type UpdateGenerationRequest struct {
	Images       []string `json:"images"`
	VideoURL     string   `json:"video_url"`
	Status       string   `json:"status"`
	CreditsCost  int      `json:"credits_cost"`
	ErrorMsg     string   `json:"error_msg"`
	TaskID       *string  `json:"task_id"`
	IsFavorite   *bool    `json:"is_favorite"`
}

type GenerationResponse struct {
	ID              uint64                 `json:"id"`
	Type            string                 `json:"type"`
	Prompt          string                 `json:"prompt"`
	ReferenceImages []string               `json:"reference_images"`
	Params          map[string]interface{} `json:"params"`
	Images          []string               `json:"images"`
	VideoURL        string                 `json:"video_url"`
	Status          string                 `json:"status"`
	CreditsCost     int                    `json:"credits_cost"`
	ErrorMsg        string                 `json:"error_msg"`
	TaskID          *string                `json:"task_id"`
	IsFavorite      bool                   `json:"is_favorite"`
	IsShared        bool                   `json:"is_shared"`
	ShareID         string                 `json:"share_id"`
	CreatedAt       int64                  `json:"created_at"`
	UpdatedAt       int64                  `json:"updated_at"`
}

type OAuthCallbackRequest struct {
	Code  string `json:"code"`
	State string `json:"state"`
}

type PromptOptimizeRequest struct {
	Prompt        string                 `json:"prompt" binding:"required"`
	CreativeMode  string                 `json:"creative_mode"`
	Style         string                 `json:"style"`
	TargetModel   string                 `json:"target_model"`
	CurrentParams map[string]interface{} `json:"current_params"`
}

type PromptOptimizeResponse struct {
	RawPrompt  string                   `json:"raw_prompt"`
	Candidates []PromptOptimizeCandidate `json:"candidates"`
	Meta       map[string]interface{} `json:"meta"`
}

type PromptOptimizeCandidate struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Prompt string `json:"prompt"`
	Reason string `json:"reason"`
}

type UploadImageRequest struct {
	Image string `json:"image" binding:"required"`
}

type UploadImageResponse struct {
	URL string `json:"url"`
}

type reviewInspirationRequest struct {
	Action string `json:"action" binding:"required,oneof=approve reject"`
	Note   string `json:"note" binding:"max=1000"`
}

type authorResponse struct {
	UserID   uint64 `json:"user_id"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

type inspirationResponse struct {
	ID               uint64         `json:"id"`
	ShareID          string         `json:"share_id"`
	Type             string         `json:"type"`
	Title            string         `json:"title"`
	Description      string         `json:"description,omitempty"`
	Prompt           string         `json:"prompt"`
	Images           []string       `json:"images"`
	VideoURL         string         `json:"video_url"`
	CoverURL         string         `json:"cover_url"`
	Tags             []string       `json:"tags,omitempty"`
	ReviewStatus     string         `json:"review_status"`
	ReviewedBySource string         `json:"reviewed_by_source,omitempty"`
	ReviewedByID     string         `json:"reviewed_by_id,omitempty"`
	ReviewedAt       int64          `json:"reviewed_at,omitempty"`
	PublishedAt      int64          `json:"published_at"`
	Author           authorResponse `json:"author"`
}
