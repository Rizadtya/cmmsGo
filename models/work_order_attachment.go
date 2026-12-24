package models

import "time"

type AttachmentKind string

const (
	AttachmentProblem    AttachmentKind = "problem"
	AttachmentCompletion AttachmentKind = "completion"

	MaxAttachmentsPerKind = 5
)

// Path stays server-side; the browser only gets the attachment ID and metadata.
type WorkOrderAttachment struct {
	ID           int64          `json:"id"`
	WorkOrderID  int64          `json:"work_order_id"`
	Kind         AttachmentKind `json:"kind"`
	Path         string         `json:"-"`
	OriginalName string         `json:"original_name"`
	Mime         string         `json:"mime"`
	SizeBytes    int64          `json:"size_bytes"`
	UploadedBy   int64          `json:"uploaded_by"`
	CreatedAt    time.Time      `json:"created_at" db:",default"`

	Uploader *User `json:"uploader,omitzero" model:"belongs_to,foreign_key=uploaded_by"`
}
