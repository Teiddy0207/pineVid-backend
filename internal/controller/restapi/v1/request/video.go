package request

type CreateVideoUpload struct {
	Title        string `json:"title" validate:"required,min=3,max=255"`
	Description  string `json:"description" validate:"max=1000"`
	Category     string `json:"category"`
	FileName     string `json:"file_name" validate:"required"`
	Visibility   string `json:"visibility" validate:"omitempty,oneof=public private unlisted"`
	ThumbnailURL string `json:"thumbnail_url"`
	Duration     string `json:"duration"`
	IsReel       bool   `json:"is_reel"`
}

type UpdateVideo struct {
	Title        string  `json:"title" validate:"omitempty,min=3,max=255"`
	Description  *string `json:"description" validate:"omitempty,max=1000"`
	Category     string  `json:"category"`
	Visibility   string  `json:"visibility" validate:"omitempty,oneof=public private unlisted"`
	ThumbnailURL *string `json:"thumbnail_url"`
}

type UpdateThumbnail struct {
	ThumbnailURL string `json:"thumbnail_url" validate:"required"`
}

type ConfirmUpload struct {
	VideoID string `json:"video_id" validate:"required"`
}

// TranscodeWebhook is the signed worker → backend webhook body
// (docs/message-contract.md §4.2).
type TranscodeWebhook struct {
	SchemaVersion   int    `json:"schema_version" validate:"eq=1"`
	JobID           string `json:"job_id" validate:"required"`
	VideoID         string `json:"video_id" validate:"required"`
	Status          string `json:"status" validate:"required,oneof=PROCESSING COMPLETED FAILED"`
	HLSMasterURL    string `json:"hls_master_url"`
	DurationSeconds int    `json:"duration_seconds,omitempty"`
	ThumbnailPath   string `json:"thumbnail_path,omitempty"`
	ErrorMessage    string `json:"error_message,omitempty"`
}

type RecordView struct {
	Ticket string `json:"ticket" validate:"required"`
}

type CreateImageUpload struct {
	FileName string `json:"file_name" validate:"required"`
}
