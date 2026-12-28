package models

import (
	"time"

	"github.com/google/uuid"
)

type TagCategory string

const (
	TagCategoryStyle  TagCategory = "style"
	TagCategoryMedium TagCategory = "medium"
	TagCategoryTheme  TagCategory = "theme"
	TagCategoryOther  TagCategory = "other"
)

type Tag struct {
	ID        uuid.UUID   `json:"id"`
	Name      string      `json:"name"`
	Slug      string      `json:"slug"`
	Category  TagCategory `json:"category"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}
