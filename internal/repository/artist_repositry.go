package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/models"
)

func CreateArtwork(
	ctx context.Context,
	tx pgx.Tx,
	artistID uuid.UUID,
	title string,
	slug string,
	description string,
	price int64,
) (*models.Artwork, error) {

	var artwork models.Artwork

	query := `
		INSERT INTO artworks (
			artist_id,
			title,
			slug,
			description,
			price,
			status
		)
		VALUES ($1, $2, $3, $4, $5, 'PUBLISHED')
		RETURNING
			id,
			artist_id,
			title,
			slug,
			description,
			price,
			status,
			is_featured,
			view_count,
			favorite_count,
			created_at,
			updated_at,
			deleted_at
	`

	err := tx.QueryRow(
		ctx,
		query,
		artistID,
		title,
		slug,
		description,
		price,
	).Scan(
		&artwork.ID,
		&artwork.ArtistId,
		&artwork.Title,
		&artwork.Slug,
		&artwork.Description,
		&artwork.Price,
		&artwork.Status,
		&artwork.IsFeatured,
		&artwork.ViewCount,
		&artwork.FavoriteCount,
		&artwork.CreatedAt,
		&artwork.UpdatedAt,
		&artwork.DeletedAt,
	)

	if err != nil {
		return nil, err
	}

	return &artwork, nil
}

func CreateArtworkTags(
	ctx context.Context,
	tx pgx.Tx,
	artworkID uuid.UUID,
	tagIDs []uuid.UUID,
) error {

	if len(tagIDs) == 0 {
		return nil
	}

	query := `
		INSERT INTO artwork_tags (artwork_id, tag_id)
		VALUES ($1, $2)
		ON CONFLICT (artwork_id, tag_id) DO NOTHING
	`

	for _, tagID := range tagIDs {
		_, err := tx.Exec(
			ctx,
			query,
			artworkID,
			tagID,
		)

		if err != nil {
			return err
		}
	}

	return nil
}

func ValidateUploadedFiles(
	ctx context.Context,
	tx pgx.Tx,
	ownerID uuid.UUID,
	fileIDs []uuid.UUID,
) error {

	if len(fileIDs) == 0 {
		return nil
	}

	var count int

	err := tx.QueryRow(
		ctx,
		`
		SELECT COUNT(*)
		FROM uploaded_files
		WHERE owner_id = $1
		  AND id = ANY($2)
		`,
		ownerID,
		fileIDs,
	).Scan(&count)

	if err != nil {
		return err
	}

	if count != len(fileIDs) {
		return fmt.Errorf("one or more images do not belong to the artist")
	}

	return nil
}

func CreateArtworkImages(
	ctx context.Context,
	tx pgx.Tx,
	artworkID uuid.UUID,
	fileIDs []uuid.UUID,
) error {

	if len(fileIDs) == 0 {
		return nil
	}

	query := `
		INSERT INTO artwork_images (
			artwork_id,
			image_url,
			file_id,
			is_primary,
			display_order
		)
		SELECT
			$1,
			uf.file_url,
			uf.id,
			ordinality = 1,
			ordinality - 1
		FROM unnest($2::uuid[]) WITH ORDINALITY AS input(file_id, ordinality)
		INNER JOIN uploaded_files uf
			ON uf.id = input.file_id
	`

	_, err := tx.Exec(
		ctx,
		query,
		artworkID,
		fileIDs,
	)

	return err
}

func FetchArtworkTags(
	ctx context.Context,
	tx pgx.Tx,
	artworkID uuid.UUID,
) ([]models.Tag, error) {

	rows, err := tx.Query(
		ctx,
		`
		SELECT
			t.id,
			t.name,
			t.created_at,
			t.updated_at
		FROM tags t
		INNER JOIN artwork_tags at
			ON at.tag_id = t.id
		WHERE at.artwork_id = $1
		ORDER BY t.name ASC
		`,
		artworkID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	tags := make([]models.Tag, 0)

	for rows.Next() {
		var tag models.Tag

		err := rows.Scan(
			&tag.ID,
			&tag.Name,
			&tag.CreatedAt,
			&tag.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		tags = append(tags, tag)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tags, nil
}

func FetchArtworkImages(
	ctx context.Context,
	tx pgx.Tx,
	artworkID uuid.UUID,
) ([]models.ArtworkImage, error) {

	rows, err := tx.Query(
		ctx,
		`
		SELECT
			id,
			artwork_id,
			image_url,
			file_id,
			is_primary,
			display_order,
			alt_text,
			created_at
		FROM artwork_images
		WHERE artwork_id = $1
		ORDER BY display_order ASC
		`,
		artworkID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	images := make([]models.ArtworkImage, 0)

	for rows.Next() {
		var image models.ArtworkImage

		err := rows.Scan(
			&image.ID,
			&image.ArtworkID,
			&image.ImageUrl,
			&image.FileID,
			&image.IsPrimary,
			&image.DisplayOrder,
			&image.AltText,
			&image.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		images = append(images, image)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return images, nil
}

func CreateTag(pool *pgxpool.Pool, name string) (*models.Tag, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var tag models.Tag

	err := pool.QueryRow(ctx, `
		INSERT INTO tags (name)
		VALUES ($1)
		RETURNING id, name, created_at, updated_at
	`, name).Scan(
		&tag.ID,
		&tag.Name,
		&tag.CreatedAt,
		&tag.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &tag, nil
}

func FetchAllTags(pool *pgxpool.Pool) ([]models.Tag, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := pool.Query(ctx, `
		SELECT id, name, created_at, updated_at
		FROM tags
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var tags []models.Tag = []models.Tag{}

	for rows.Next() {
		var tag models.Tag
		err = rows.Scan(
			&tag.ID,
			&tag.Name,
			&tag.CreatedAt,
			&tag.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		tags = append(tags, tag)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return tags, nil
}
