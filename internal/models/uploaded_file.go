package models

import (
	"time"

	"github.com/google/uuid"
)

type UploadedFile struct {
	ID            uuid.UUID `json:"id"`
	OwnerID       uuid.UUID `json:"owner_id"`
	StorageDriver string    `json:"storage_driver"`
	Bucket        *string   `json:"bucket,omitempty"`
	ObjectKey     string    `json:"object_key"`
	OriginalName  string    `json:"original_name"`
	ContentType   string    `json:"content_type"`
	SizeBytes     int64     `json:"size_bytes"`
	PublicURL     *string   `json:"public_url,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}
