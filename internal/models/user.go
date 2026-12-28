package models

import (
	"time"

	"github.com/google/uuid"
)

type UserRole string

const (
	RoleBuyer  UserRole = "BUYER"
	RoleArtist UserRole = "ARTIST"
	RoleAdmin  UserRole = "ADMIN"
)

type User struct {
	ID              uuid.UUID  `json:"id"`
	Role            UserRole   `json:"role"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	UserName        string     `json:"user_name"`
	IsActive        bool       `json:"is_active"`
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	HashedPassword  *string    `json:"-" validate:"required_without=GoogleId"`
	GoogleId        *string    `json:"-" validate:"required_without=HashedPassword"`
	AvatarUrl       *string    `json:"avatar_url,omitempty"`
	PhoneNumber     *string    `json:"phone_number,omitempty"`
	Location        *string    `json:"location,omitempty"`
	DeletedAt       *time.Time `json:"deleted_at,omitempty"`
}
