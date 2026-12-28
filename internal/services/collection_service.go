package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/models"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/repository"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/response"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/utils"
)

type CollectionService struct {
	pool *pgxpool.Pool
}

func NewCollectionService(pool *pgxpool.Pool) *CollectionService {
	return &CollectionService{pool: pool}
}

func (s *CollectionService) CreateCollection(ctx context.Context, artistID uuid.UUID, name string, description, coverImageURL *string, isPublic *bool) (*models.Collection, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, response.BadRequest("collection name is required")
	}
	pub := true
	if isPublic != nil {
		pub = *isPublic
	}
	slug := utils.GenerateUniqueSlug(name)
	return repository.CreateCollection(ctx, s.pool, artistID, name, slug, description, coverImageURL, pub)
}

func (s *CollectionService) ListArtistCollections(ctx context.Context, artistID uuid.UUID) ([]models.Collection, error) {
	return repository.ListArtistCollections(ctx, s.pool, artistID)
}

func (s *CollectionService) GetArtistCollectionDetail(ctx context.Context, artistID, collectionID uuid.UUID) (*models.CollectionDetail, error) {
	c, err := repository.GetArtistCollectionByID(ctx, s.pool, artistID, collectionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("collection not found")
		}
		return nil, err
	}
	artworks, err := repository.FetchCollectionArtworks(ctx, s.pool, c.ID, false)
	if err != nil {
		return nil, err
	}
	return &models.CollectionDetail{Collection: *c, Artworks: artworks}, nil
}

func (s *CollectionService) UpdateCollection(ctx context.Context, artistID, collectionID uuid.UUID, name, description, coverImageURL *string, isPublic *bool) (*models.Collection, error) {
	if name != nil {
		trimmed := strings.TrimSpace(*name)
		if trimmed == "" {
			return nil, response.BadRequest("collection name cannot be empty")
		}
		name = &trimmed
	}
	c, err := repository.UpdateCollection(ctx, s.pool, artistID, collectionID, name, description, coverImageURL, isPublic)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("collection not found")
		}
		return nil, err
	}
	return c, nil
}

func (s *CollectionService) DeleteCollection(ctx context.Context, artistID, collectionID uuid.UUID) error {
	deleted, err := repository.DeleteCollection(ctx, s.pool, artistID, collectionID)
	if err != nil {
		return err
	}
	if !deleted {
		return response.NotFound("collection not found")
	}
	return nil
}

func (s *CollectionService) AddOrReorderArtworks(ctx context.Context, artistID, collectionID uuid.UUID, items []repository.CollectionArtworkOrder) (*models.CollectionDetail, error) {
	if len(items) == 0 {
		return nil, response.BadRequest("at least one artwork item is required")
	}
	ids := make([]uuid.UUID, 0, len(items))
	seen := make(map[uuid.UUID]struct{}, len(items))
	deduped := make([]repository.CollectionArtworkOrder, 0, len(items))
	for _, item := range items {
		if item.DisplayOrder < 0 {
			return nil, response.BadRequest("display_order cannot be negative")
		}
		if _, exists := seen[item.ArtworkID]; exists {
			continue
		}
		seen[item.ArtworkID] = struct{}{}
		ids = append(ids, item.ArtworkID)
		deduped = append(deduped, item)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var ownsCollection bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM collections WHERE id = $1 AND artist_id = $2)`, collectionID, artistID).Scan(&ownsCollection); err != nil {
		return nil, err
	}
	if !ownsCollection {
		return nil, response.NotFound("collection not found or does not belong to the current artist")
	}

	if err := repository.ValidateArtistOwnsArtworks(ctx, tx, artistID, ids); err != nil {
		return nil, err
	}
	if err := repository.UpsertCollectionArtworks(ctx, tx, collectionID, deduped); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetArtistCollectionDetail(ctx, artistID, collectionID)
}

func (s *CollectionService) RemoveArtworkFromCollection(ctx context.Context, artistID, collectionID, artworkID uuid.UUID) error {
	removed, err := repository.RemoveCollectionArtwork(ctx, s.pool, artistID, collectionID, artworkID)
	if err != nil {
		return err
	}
	if !removed {
		return response.NotFound("artwork not found in this collection")
	}
	return nil
}

// ---------- Public Discovery ----------

func (s *CollectionService) SearchArtworks(ctx context.Context, filter repository.ArtworkSearchFilter) ([]models.PublicArtwork, int64, error) {
	if filter.MinPrice != nil && *filter.MinPrice < 0 {
		return nil, 0, response.BadRequest("min_price cannot be negative")
	}
	if filter.MaxPrice != nil && *filter.MaxPrice < 0 {
		return nil, 0, response.BadRequest("max_price cannot be negative")
	}
	if filter.MinPrice != nil && filter.MaxPrice != nil && *filter.MinPrice > *filter.MaxPrice {
		return nil, 0, response.BadRequest("min_price cannot exceed max_price")
	}
	return repository.SearchPublicArtworks(ctx, s.pool, filter)
}

func (s *CollectionService) GetPublicArtworkBySlug(ctx context.Context, slug string) (*models.PublicArtwork, error) {
	pa, err := repository.GetPublicArtworkBySlug(ctx, s.pool, slug, true)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("artwork not found")
		}
		return nil, err
	}
	return pa, nil
}

func (s *CollectionService) ListPublicArtists(ctx context.Context, search *string, limit, offset int) ([]models.PublicArtistSummary, int64, error) {
	return repository.ListPublicArtists(ctx, s.pool, search, limit, offset)
}

func (s *CollectionService) GetPublicArtistPortfolio(ctx context.Context, userName string) (*models.PublicArtistPortfolio, error) {
	artist, err := repository.GetPublicArtistByUserName(ctx, s.pool, userName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("artist not found")
		}
		return nil, err
	}
	all := "ALL"
	artworks, _, err := repository.SearchPublicArtworks(ctx, s.pool, repository.ArtworkSearchFilter{
		ArtistID:     &artist.ID,
		Availability: &all,
		Limit:        100,
		Offset:       0,
	})
	if err != nil {
		return nil, err
	}
	collections, _, err := repository.ListPublicCollections(ctx, s.pool, nil, &artist.ID, 100, 0)
	if err != nil {
		return nil, err
	}
	return &models.PublicArtistPortfolio{
		PublicArtistSummary: *artist,
		Artworks:            artworks,
		Collections:         collections,
		ContestAwards:       make([]any, 0), // Populated in Phase 5
	}, nil
}

func (s *CollectionService) ListPublicCollections(ctx context.Context, search *string, artistID *uuid.UUID, limit, offset int) ([]models.Collection, int64, error) {
	return repository.ListPublicCollections(ctx, s.pool, search, artistID, limit, offset)
}

func (s *CollectionService) GetPublicCollectionBySlug(ctx context.Context, slug string) (*models.CollectionDetail, error) {
	c, artist, err := repository.GetPublicCollectionBySlug(ctx, s.pool, slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("collection not found")
		}
		return nil, err
	}
	artworks, err := repository.FetchCollectionArtworks(ctx, s.pool, c.ID, true)
	if err != nil {
		return nil, err
	}
	c.ArtworkCount = int64(len(artworks))
	return &models.CollectionDetail{Collection: *c, Artist: artist, Artworks: artworks}, nil
}

func (s *CollectionService) GetActiveFeatured(ctx context.Context) (*models.FeaturedPublicResponse, error) {
	return repository.GetActiveFeaturedPublic(ctx, s.pool)
}

// ---------- Admin Featured Content ----------

func (s *CollectionService) ListFeaturedAdmin(ctx context.Context, itemType *string, isActive *bool, limit, offset int) ([]models.FeaturedItem, int64, error) {
	return repository.ListFeaturedItemsAdmin(ctx, s.pool, itemType, isActive, limit, offset)
}

func (s *CollectionService) CreateFeatured(ctx context.Context, adminID uuid.UUID, itemType models.FeaturedItemType, itemID uuid.UUID, position int, startsAt, endsAt *time.Time, isActive *bool) (*models.FeaturedItem, error) {
	if itemType != models.FeaturedTypeArtist && itemType != models.FeaturedTypeArtwork {
		return nil, response.BadRequest("item_type must be 'artist' or 'artwork'")
	}
	if position < 0 {
		return nil, response.BadRequest("position cannot be negative")
	}
	if startsAt != nil && endsAt != nil && !endsAt.After(*startsAt) {
		return nil, response.BadRequest("ends_at must be after starts_at")
	}
	active := true
	if isActive != nil {
		active = *isActive
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	fi, err := repository.CreateFeaturedItem(ctx, tx, itemType, itemID, position, startsAt, endsAt, active, adminID)
	if err != nil {
		return nil, err
	}
	if err := repository.LogAdminAction(ctx, tx, adminID, "item_featured", string(itemType), itemID, map[string]any{
		"featured_item_id": fi.ID,
		"position":         position,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return fi, nil
}

func (s *CollectionService) UpdateFeatured(ctx context.Context, adminID, featuredID uuid.UUID, position *int, startsAt, endsAt *time.Time, isActive *bool) (*models.FeaturedItem, error) {
	if position != nil && *position < 0 {
		return nil, response.BadRequest("position cannot be negative")
	}
	if startsAt != nil && endsAt != nil && !endsAt.After(*startsAt) {
		return nil, response.BadRequest("ends_at must be after starts_at")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	fi, err := repository.UpdateFeaturedItem(ctx, tx, featuredID, position, startsAt, endsAt, isActive)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("featured item not found")
		}
		return nil, err
	}
	if err := repository.LogAdminAction(ctx, tx, adminID, "featured_item_updated", string(fi.ItemType), fi.ItemID, map[string]any{
		"featured_item_id": fi.ID,
		"position":         fi.Position,
		"is_active":        fi.IsActive,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return fi, nil
}

func (s *CollectionService) DeleteFeatured(ctx context.Context, adminID, featuredID uuid.UUID) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	fi, err := repository.DeleteFeaturedItem(ctx, tx, featuredID)
	if err != nil {
		return err
	}
	if err := repository.LogAdminAction(ctx, tx, adminID, "featured_item_removed", string(fi.ItemType), fi.ItemID, map[string]any{
		"featured_item_id": fi.ID,
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
