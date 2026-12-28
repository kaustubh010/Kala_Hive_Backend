package models

import (
	"time"

	"github.com/google/uuid"
)

type Collection struct {
	ID            uuid.UUID `json:"id"`
	ArtistID      uuid.UUID `json:"artist_id"`
	Name          string    `json:"name"`
	Slug          string    `json:"slug"`
	Description   *string   `json:"description,omitempty"`
	CoverImageURL *string   `json:"cover_image_url,omitempty"`
	IsPublic      bool      `json:"is_public"`
	ArtworkCount  int64     `json:"artwork_count,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type CollectionArtworkItem struct {
	Artwork
	DisplayOrder int            `json:"display_order"`
	Tags         []Tag          `json:"tags"`
	Images       []ArtworkImage `json:"images"`
}

type CollectionDetail struct {
	Collection
	Artist   *PublicArtistSummary    `json:"artist,omitempty"`
	Artworks []CollectionArtworkItem `json:"artworks"`
}

type FeaturedItemType string

const (
	FeaturedTypeArtist  FeaturedItemType = "artist"
	FeaturedTypeArtwork FeaturedItemType = "artwork"
)

type FeaturedItem struct {
	ID        uuid.UUID        `json:"id"`
	ItemType  FeaturedItemType `json:"item_type"`
	ItemID    uuid.UUID        `json:"item_id"`
	Position  int              `json:"position"`
	StartsAt  *time.Time       `json:"starts_at,omitempty"`
	EndsAt    *time.Time       `json:"ends_at,omitempty"`
	IsActive  bool             `json:"is_active"`
	CreatedBy uuid.UUID        `json:"created_by"`
	CreatedAt time.Time        `json:"created_at"`
}

type PublicArtistSummary struct {
	ID                 uuid.UUID          `json:"id"`
	Name               string             `json:"name"`
	UserName           string             `json:"user_name"`
	AvatarURL          *string            `json:"avatar_url,omitempty"`
	Location           *string            `json:"location,omitempty"`
	VerificationStatus VerificationStatus `json:"verification_status"`
	Bio                *string            `json:"bio,omitempty"`
	CoverImageURL      *string            `json:"cover_image_url,omitempty"`
	InstagramHandle    *string            `json:"instagram_handle,omitempty"`
	YoutubeHandle      *string            `json:"youtube_handle,omitempty"`
	WebsiteURL         *string            `json:"website_url,omitempty"`
	PortfolioTags      []string           `json:"portfolio_tags"`
	TotalSales         int                `json:"total_sales"`
	AverageRating      *float64           `json:"average_rating,omitempty"`
}

type PublicArtwork struct {
	Artwork
	Artist *PublicArtistSummary `json:"artist,omitempty"`
	Tags   []Tag                `json:"tags"`
	Images []ArtworkImage       `json:"images"`
}

type PublicArtistPortfolio struct {
	PublicArtistSummary
	Artworks      []PublicArtwork `json:"artworks"`
	Collections   []Collection    `json:"collections"`
	ContestAwards []any           `json:"contest_awards"`
}

type FeaturedPublicResponse struct {
	Artists  []PublicArtistSummary `json:"artists"`
	Artworks []PublicArtwork       `json:"artworks"`
}
