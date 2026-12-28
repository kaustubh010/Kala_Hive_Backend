package models

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusDraft     Status = "DRAFT"
	StatusPublished Status = "PUBLISHED"
	StatusSold      Status = "SOLD"
	StatusArchived  Status = "ARCHIVED"
)

type Artwork struct {
	ID            uuid.UUID  `json:"id"`
	ArtistId      uuid.UUID  `json:"artist_id"`
	Title         string     `json:"title"`
	Slug          string     `json:"slug"`
	Description   *string    `json:"description,omitempty"`
	Price         *int64     `json:"price"`
	Currency      string     `json:"currency"`
	Medium        *string    `json:"medium,omitempty"`
	Style         *string    `json:"style,omitempty"`
	Status        Status     `json:"status"`
	IsFeatured    bool       `json:"is_featured"`
	ViewCount     int64      `json:"views"`
	FavoriteCount int64      `json:"favorite"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	DeletedAt     *time.Time `json:"deleted_at,omitempty"`
}
