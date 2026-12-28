package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type VerificationStatus string

const (
	VerificationUnverified VerificationStatus = "unverified"
	VerificationPending    VerificationStatus = "pending"
	VerificationApproved   VerificationStatus = "approved"
	VerificationRejected   VerificationStatus = "rejected"
)

type ArtistProfile struct {
	ID                 uuid.UUID          `json:"id"`
	UserID             uuid.UUID          `json:"user_id"`
	VerificationStatus VerificationStatus `json:"verification_status"`
	VerifiedAt         *time.Time         `json:"verified_at,omitempty"`
	VerifiedBy         *uuid.UUID         `json:"verified_by,omitempty"`
	RejectionReason    *string            `json:"rejection_reason,omitempty"`
	Bio                *string            `json:"bio,omitempty"`
	CoverImageURL      *string            `json:"cover_image_url,omitempty"`
	InstagramHandle    *string            `json:"instagram_handle,omitempty"`
	YoutubeHandle      *string            `json:"youtube_handle,omitempty"`
	WebsiteURL         *string            `json:"website_url,omitempty"`
	PortfolioTags      []string           `json:"portfolio_tags"`
	TotalSales         int                `json:"total_sales"`
	AverageRating      *float64           `json:"average_rating,omitempty"`
	CreatedAt          time.Time          `json:"created_at"`
	UpdatedAt          time.Time          `json:"updated_at"`
}

type ArtistVerificationRequest struct {
	ID                uuid.UUID          `json:"id"`
	ArtistID          uuid.UUID          `json:"artist_id"`
	Status            VerificationStatus `json:"status"`
	SampleArtworkURLs []string           `json:"sample_artwork_urls"`
	AdminNotes        *string            `json:"admin_notes,omitempty"`
	ReviewedBy        *uuid.UUID         `json:"reviewed_by,omitempty"`
	ReviewedAt        *time.Time         `json:"reviewed_at,omitempty"`
	CreatedAt         time.Time          `json:"created_at"`
}

type ArtistDashboard struct {
	VerificationStatus VerificationStatus `json:"verification_status"`
	TotalArtworks      int64              `json:"total_artworks"`
	PublishedArtworks  int64              `json:"published_artworks"`
	DraftArtworks      int64              `json:"draft_artworks"`
	SoldArtworks       int64              `json:"sold_artworks"`
	ArchivedArtworks   int64              `json:"archived_artworks"`
	TotalViews         int64              `json:"total_views"`
	TotalFavorites     int64              `json:"total_favorites"`
	TotalSales         int                `json:"total_sales"`
	AverageRating      *float64           `json:"average_rating,omitempty"`
	PendingOrders      int64              `json:"pending_orders"`
}

type AdminAction struct {
	ID         uuid.UUID       `json:"id"`
	AdminID    uuid.UUID       `json:"admin_id"`
	ActionType string          `json:"action_type"`
	EntityType string          `json:"entity_type"`
	EntityID   uuid.UUID       `json:"entity_id"`
	Metadata   json.RawMessage `json:"metadata,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
}
