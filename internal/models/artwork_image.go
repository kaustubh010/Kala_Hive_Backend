package models

import (
	"time"

	"github.com/google/uuid"
)

type ArtworkImage struct {
	ID           uuid.UUID `json:"id"`
	ArtworkID    uuid.UUID `json:"-"`
	ImageUrl     string    `json:"image_url"`
	FileID       uuid.UUID `json:"file_id"`
	IsPrimary    bool      `json:"is_primary"`
	DisplayOrder int       `json:"display_order"`
	AltText      *string   `json:"alt_text,omitempty"`
	CreatedAt    time.Time
}
