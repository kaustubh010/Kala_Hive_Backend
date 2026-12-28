package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kaustubh010/Kala_Hive_Backend/internal/models"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/repository"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/utils"
)

type CreateArtworkResponse struct {
	models.Artwork
	Tags   []models.Tag          `json:"tags"`
	Images []models.ArtworkImage `json:"images"`
}

type ArtistService struct {
	pool *pgxpool.Pool
}

func NewArtistService(pool *pgxpool.Pool) *ArtistService {
	return &ArtistService{
		pool: pool,
	}
}

func (s *ArtistService) CreateArtwork(
	artistID uuid.UUID,
	title string,
	description string,
	price int64,
	imageIDs []uuid.UUID,
	tagIDs []uuid.UUID,
) (*CreateArtworkResponse, error) {

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	// Basic validation
	title = strings.TrimSpace(title)

	if title == "" {
		return nil, fmt.Errorf("title is required")
	}

	if price < 0 {
		return nil, fmt.Errorf("price cannot be negative")
	}

	if len(imageIDs) == 0 {
		return nil, fmt.Errorf("at least one image is required")
	}

	// Generate unique slug.
	slug := utils.GenerateUniqueSlug(title)

	// Start transaction.
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}

	defer tx.Rollback(ctx)

	// --------------------------------------------------
	// 1. Create artwork
	// --------------------------------------------------

	artwork, err := repository.CreateArtwork(
		ctx,
		tx,
		artistID,
		title,
		slug,
		description,
		price,
	)

	if err != nil {
		return nil, err
	}

	// --------------------------------------------------
	// 2. Validate uploaded files belong to artist
	// --------------------------------------------------

	err = repository.ValidateUploadedFiles(
		ctx,
		tx,
		artistID,
		imageIDs,
	)

	if err != nil {
		return nil, err
	}

	// --------------------------------------------------
	// 3. Create artwork tags
	// --------------------------------------------------

	err = repository.CreateArtworkTags(
		ctx,
		tx,
		artwork.ID,
		tagIDs,
	)

	if err != nil {
		return nil, err
	}

	// --------------------------------------------------
	// 4. Create artwork images
	// --------------------------------------------------

	err = repository.CreateArtworkImages(
		ctx,
		tx,
		artwork.ID,
		imageIDs,
	)

	if err != nil {
		return nil, err
	}

	// --------------------------------------------------
	// 5. Fetch tags
	// --------------------------------------------------

	tags, err := repository.FetchArtworkTags(
		ctx,
		tx,
		artwork.ID,
	)

	if err != nil {
		return nil, err
	}

	// --------------------------------------------------
	// 6. Fetch images
	// --------------------------------------------------

	images, err := repository.FetchArtworkImages(
		ctx,
		tx,
		artwork.ID,
	)

	if err != nil {
		return nil, err
	}

	// --------------------------------------------------
	// 7. Commit
	// --------------------------------------------------

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	// --------------------------------------------------
	// 8. Return complete response
	// --------------------------------------------------

	return &CreateArtworkResponse{
		Artwork: *artwork,
		Tags:    tags,
		Images:  images,
	}, nil
}
