package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/models"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/response"
)

func CreateArtwork(
	ctx context.Context,
	tx pgx.Tx,
	artistID uuid.UUID,
	title string,
	slug string,
	description *string,
	price *int64,
	currency string,
	medium *string,
	style *string,
	status models.Status,
) (*models.Artwork, error) {
	var artwork models.Artwork

	query := `
		INSERT INTO artworks (
			artist_id,
			title,
			slug,
			description,
			price,
			currency,
			medium,
			style,
			status
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING
			id,
			artist_id,
			title,
			slug,
			description,
			price,
			currency,
			medium,
			style,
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
		currency,
		medium,
		style,
		status,
	).Scan(
		&artwork.ID,
		&artwork.ArtistId,
		&artwork.Title,
		&artwork.Slug,
		&artwork.Description,
		&artwork.Price,
		&artwork.Currency,
		&artwork.Medium,
		&artwork.Style,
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

func UpdateArtwork(
	ctx context.Context,
	tx pgx.Tx,
	artistID uuid.UUID,
	artworkID uuid.UUID,
	title *string,
	description *string,
	price *int64,
	currency *string,
	medium *string,
	style *string,
) (*models.Artwork, error) {
	var artwork models.Artwork

	query := `
		UPDATE artworks
		SET
			title = COALESCE($3, title),
			description = COALESCE($4, description),
			price = COALESCE($5, price),
			currency = COALESCE($6, currency),
			medium = COALESCE($7, medium),
			style = COALESCE($8, style),
			updated_at = now()
		WHERE id = $1 AND artist_id = $2 AND deleted_at IS NULL
		RETURNING
			id,
			artist_id,
			title,
			slug,
			description,
			price,
			currency,
			medium,
			style,
			status,
			is_featured,
			view_count,
			favorite_count,
			created_at,
			updated_at,
			deleted_at
	`

	err := tx.QueryRow(ctx, query, artworkID, artistID, title, description, price, currency, medium, style).Scan(
		&artwork.ID,
		&artwork.ArtistId,
		&artwork.Title,
		&artwork.Slug,
		&artwork.Description,
		&artwork.Price,
		&artwork.Currency,
		&artwork.Medium,
		&artwork.Style,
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

func UpdateArtworkStatus(ctx context.Context, pool *pgxpool.Pool, artistID, artworkID uuid.UUID, status models.Status) (*models.Artwork, error) {
	var artwork models.Artwork
	err := pool.QueryRow(ctx, `
		UPDATE artworks
		SET status = $3, updated_at = now()
		WHERE id = $1 AND artist_id = $2 AND deleted_at IS NULL
		RETURNING
			id, artist_id, title, slug, description, price, currency, medium, style,
			status, is_featured, view_count, favorite_count, created_at, updated_at, deleted_at
	`, artworkID, artistID, status).Scan(
		&artwork.ID,
		&artwork.ArtistId,
		&artwork.Title,
		&artwork.Slug,
		&artwork.Description,
		&artwork.Price,
		&artwork.Currency,
		&artwork.Medium,
		&artwork.Style,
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

func SoftDeleteArtwork(ctx context.Context, pool *pgxpool.Pool, artistID, artworkID uuid.UUID) (bool, error) {
	tag, err := pool.Exec(ctx, `
		UPDATE artworks
		SET deleted_at = now(), updated_at = now()
		WHERE id = $1 AND artist_id = $2 AND deleted_at IS NULL
	`, artworkID, artistID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func FetchArtistArtworkByID(ctx context.Context, pool *pgxpool.Pool, artistID, artworkID uuid.UUID) (*models.Artwork, error) {
	var artwork models.Artwork
	err := pool.QueryRow(ctx, `
		SELECT
			id, artist_id, title, slug, description, price, currency, medium, style,
			status, is_featured, view_count, favorite_count, created_at, updated_at, deleted_at
		FROM artworks
		WHERE id = $1 AND artist_id = $2 AND deleted_at IS NULL
	`, artworkID, artistID).Scan(
		&artwork.ID,
		&artwork.ArtistId,
		&artwork.Title,
		&artwork.Slug,
		&artwork.Description,
		&artwork.Price,
		&artwork.Currency,
		&artwork.Medium,
		&artwork.Style,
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

func FetchArtistArtworks(ctx context.Context, pool *pgxpool.Pool, artistID uuid.UUID, status *string, limit, offset int) ([]models.Artwork, int64, error) {
	var total int64
	countQuery := `
		SELECT COUNT(*)
		FROM artworks
		WHERE artist_id = $1 AND deleted_at IS NULL
		  AND ($2::text IS NULL OR status = $2)
	`
	if err := pool.QueryRow(ctx, countQuery, artistID, status).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := pool.Query(ctx, `
		SELECT
			id, artist_id, title, slug, description, price, currency, medium, style,
			status, is_featured, view_count, favorite_count, created_at, updated_at, deleted_at
		FROM artworks
		WHERE artist_id = $1 AND deleted_at IS NULL
		  AND ($2::text IS NULL OR status = $2)
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4
	`, artistID, status, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	artworks := make([]models.Artwork, 0)
	for rows.Next() {
		var a models.Artwork
		if err := rows.Scan(
			&a.ID,
			&a.ArtistId,
			&a.Title,
			&a.Slug,
			&a.Description,
			&a.Price,
			&a.Currency,
			&a.Medium,
			&a.Style,
			&a.Status,
			&a.IsFeatured,
			&a.ViewCount,
			&a.FavoriteCount,
			&a.CreatedAt,
			&a.UpdatedAt,
			&a.DeletedAt,
		); err != nil {
			return nil, 0, err
		}
		artworks = append(artworks, a)
	}
	return artworks, total, rows.Err()
}

func CreateArtworkTags(ctx context.Context, tx pgx.Tx, artworkID uuid.UUID, tagIDs []uuid.UUID) error {
	if len(tagIDs) == 0 {
		return nil
	}
	query := `
		INSERT INTO artwork_tags (artwork_id, tag_id)
		VALUES ($1, $2)
		ON CONFLICT (artwork_id, tag_id) DO NOTHING
	`
	for _, tagID := range tagIDs {
		if _, err := tx.Exec(ctx, query, artworkID, tagID); err != nil {
			return err
		}
	}
	return nil
}

func DeleteArtworkTags(ctx context.Context, tx pgx.Tx, artworkID uuid.UUID) error {
	_, err := tx.Exec(ctx, `DELETE FROM artwork_tags WHERE artwork_id = $1`, artworkID)
	return err
}

func ValidateTagsExist(ctx context.Context, tx pgx.Tx, tagIDs []uuid.UUID) error {
	if len(tagIDs) == 0 {
		return nil
	}

	rows, err := tx.Query(ctx, `SELECT id FROM tags WHERE id = ANY($1)`, tagIDs)
	if err != nil {
		return err
	}
	defer rows.Close()

	found := make(map[uuid.UUID]struct{}, len(tagIDs))
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return err
		}
		found[id] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return err
	}

	missing := make([]string, 0)
	for _, id := range tagIDs {
		if _, ok := found[id]; !ok {
			missing = append(missing, id.String())
		}
	}
	if len(missing) > 0 {
		return response.BadRequest(fmt.Sprintf("tag(s) not found: %s", strings.Join(missing, ", ")))
	}
	return nil
}

func ValidateUploadedFiles(ctx context.Context, tx pgx.Tx, ownerID uuid.UUID, fileIDs []uuid.UUID) error {
	if len(fileIDs) == 0 {
		return nil
	}

	rows, err := tx.Query(ctx, `
		SELECT id, owner_id
		FROM uploaded_files
		WHERE id = ANY($1)
	`, fileIDs)
	if err != nil {
		return err
	}
	defer rows.Close()

	owners := make(map[uuid.UUID]uuid.UUID, len(fileIDs))
	for rows.Next() {
		var id, fileOwner uuid.UUID
		if err := rows.Scan(&id, &fileOwner); err != nil {
			return err
		}
		owners[id] = fileOwner
	}
	if err := rows.Err(); err != nil {
		return err
	}

	missing := make([]string, 0)
	notOwned := make([]string, 0)
	for _, id := range fileIDs {
		fileOwner, exists := owners[id]
		if !exists {
			missing = append(missing, id.String())
			continue
		}
		if fileOwner != ownerID {
			notOwned = append(notOwned, id.String())
		}
	}

	if len(missing) > 0 && len(notOwned) > 0 {
		return response.BadRequest(fmt.Sprintf(
			"uploaded file(s) not found: %s; file(s) not owned by current user: %s",
			strings.Join(missing, ", "),
			strings.Join(notOwned, ", "),
		))
	}
	if len(missing) > 0 {
		return response.BadRequest(fmt.Sprintf("uploaded file(s) not found: %s", strings.Join(missing, ", ")))
	}
	if len(notOwned) > 0 {
		return response.Forbidden(fmt.Sprintf("uploaded file(s) do not belong to the current user: %s", strings.Join(notOwned, ", ")))
	}
	return nil
}

func CreateArtworkImages(ctx context.Context, tx pgx.Tx, artworkID uuid.UUID, fileIDs []uuid.UUID) error {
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
	_, err := tx.Exec(ctx, query, artworkID, fileIDs)
	return err
}

func DeleteArtworkImages(ctx context.Context, tx pgx.Tx, artworkID uuid.UUID) error {
	_, err := tx.Exec(ctx, `DELETE FROM artwork_images WHERE artwork_id = $1`, artworkID)
	return err
}

type dbQuerier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func FetchArtworkTags(ctx context.Context, q dbQuerier, artworkID uuid.UUID) ([]models.Tag, error) {
	rows, err := q.Query(ctx, `
		SELECT t.id, t.name, t.slug, t.category, t.created_at, t.updated_at
		FROM tags t
		INNER JOIN artwork_tags at ON at.tag_id = t.id
		WHERE at.artwork_id = $1
		ORDER BY t.name ASC
	`, artworkID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := make([]models.Tag, 0)
	for rows.Next() {
		var tag models.Tag
		if err := rows.Scan(&tag.ID, &tag.Name, &tag.Slug, &tag.Category, &tag.CreatedAt, &tag.UpdatedAt); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, rows.Err()
}

func FetchArtworkImages(ctx context.Context, q dbQuerier, artworkID uuid.UUID) ([]models.ArtworkImage, error) {
	rows, err := q.Query(ctx, `
		SELECT id, artwork_id, image_url, file_id, is_primary, display_order, alt_text, created_at
		FROM artwork_images
		WHERE artwork_id = $1
		ORDER BY display_order ASC
	`, artworkID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	images := make([]models.ArtworkImage, 0)
	for rows.Next() {
		var image models.ArtworkImage
		if err := rows.Scan(
			&image.ID,
			&image.ArtworkID,
			&image.ImageUrl,
			&image.FileID,
			&image.IsPrimary,
			&image.DisplayOrder,
			&image.AltText,
			&image.CreatedAt,
		); err != nil {
			return nil, err
		}
		images = append(images, image)
	}
	return images, rows.Err()
}

func CreateTag(pool *pgxpool.Pool, name, slug string, category models.TagCategory) (*models.Tag, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var tag models.Tag
	err := pool.QueryRow(ctx, `
		INSERT INTO tags (name, slug, category)
		VALUES ($1, $2, $3)
		RETURNING id, name, slug, category, created_at, updated_at
	`, name, slug, category).Scan(
		&tag.ID,
		&tag.Name,
		&tag.Slug,
		&tag.Category,
		&tag.CreatedAt,
		&tag.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &tag, nil
}

func FetchAllTags(pool *pgxpool.Pool, category *string) ([]models.Tag, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := pool.Query(ctx, `
		SELECT id, name, slug, category, created_at, updated_at
		FROM tags
		WHERE ($1::text IS NULL OR category = $1)
		ORDER BY created_at DESC
	`, category)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := make([]models.Tag, 0)
	for rows.Next() {
		var tag models.Tag
		if err := rows.Scan(&tag.ID, &tag.Name, &tag.Slug, &tag.Category, &tag.CreatedAt, &tag.UpdatedAt); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, rows.Err()
}

// ---------- Artist Profiles & Verification ----------

func CreateArtistProfile(
	ctx context.Context,
	tx pgx.Tx,
	userID uuid.UUID,
	status models.VerificationStatus,
	bio, coverImageURL, instagramHandle, youtubeHandle, websiteURL *string,
	portfolioTags []string,
) (*models.ArtistProfile, error) {
	if portfolioTags == nil {
		portfolioTags = []string{}
	}
	var profile models.ArtistProfile
	err := tx.QueryRow(ctx, `
		INSERT INTO artist_profiles (
			user_id, verification_status, bio, cover_image_url,
			instagram_handle, youtube_handle, website_url, portfolio_tags
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING
			id, user_id, verification_status, verified_at, verified_by, rejection_reason,
			bio, cover_image_url, instagram_handle, youtube_handle, website_url,
			portfolio_tags, total_sales, average_rating, created_at, updated_at
	`, userID, status, bio, coverImageURL, instagramHandle, youtubeHandle, websiteURL, portfolioTags).Scan(
		&profile.ID,
		&profile.UserID,
		&profile.VerificationStatus,
		&profile.VerifiedAt,
		&profile.VerifiedBy,
		&profile.RejectionReason,
		&profile.Bio,
		&profile.CoverImageURL,
		&profile.InstagramHandle,
		&profile.YoutubeHandle,
		&profile.WebsiteURL,
		&profile.PortfolioTags,
		&profile.TotalSales,
		&profile.AverageRating,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func GetArtistProfileByUserID(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (*models.ArtistProfile, error) {
	var profile models.ArtistProfile
	err := pool.QueryRow(ctx, `
		SELECT
			id, user_id, verification_status, verified_at, verified_by, rejection_reason,
			bio, cover_image_url, instagram_handle, youtube_handle, website_url,
			portfolio_tags, total_sales, average_rating, created_at, updated_at
		FROM artist_profiles
		WHERE user_id = $1
	`, userID).Scan(
		&profile.ID,
		&profile.UserID,
		&profile.VerificationStatus,
		&profile.VerifiedAt,
		&profile.VerifiedBy,
		&profile.RejectionReason,
		&profile.Bio,
		&profile.CoverImageURL,
		&profile.InstagramHandle,
		&profile.YoutubeHandle,
		&profile.WebsiteURL,
		&profile.PortfolioTags,
		&profile.TotalSales,
		&profile.AverageRating,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func GetArtistVerificationStatus(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (models.VerificationStatus, error) {
	var status models.VerificationStatus
	err := pool.QueryRow(ctx, `
		SELECT verification_status FROM artist_profiles WHERE user_id = $1
	`, userID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.VerificationUnverified, nil
	}
	return status, err
}

func UpdateArtistProfile(
	ctx context.Context,
	pool *pgxpool.Pool,
	userID uuid.UUID,
	bio, coverImageURL, instagramHandle, youtubeHandle, websiteURL *string,
	portfolioTags []string,
) (*models.ArtistProfile, error) {
	var profile models.ArtistProfile
	err := pool.QueryRow(ctx, `
		UPDATE artist_profiles
		SET
			bio = COALESCE($2, bio),
			cover_image_url = COALESCE($3, cover_image_url),
			instagram_handle = COALESCE($4, instagram_handle),
			youtube_handle = COALESCE($5, youtube_handle),
			website_url = COALESCE($6, website_url),
			portfolio_tags = COALESCE($7, portfolio_tags),
			updated_at = now()
		WHERE user_id = $1
		RETURNING
			id, user_id, verification_status, verified_at, verified_by, rejection_reason,
			bio, cover_image_url, instagram_handle, youtube_handle, website_url,
			portfolio_tags, total_sales, average_rating, created_at, updated_at
	`, userID, bio, coverImageURL, instagramHandle, youtubeHandle, websiteURL, portfolioTags).Scan(
		&profile.ID,
		&profile.UserID,
		&profile.VerificationStatus,
		&profile.VerifiedAt,
		&profile.VerifiedBy,
		&profile.RejectionReason,
		&profile.Bio,
		&profile.CoverImageURL,
		&profile.InstagramHandle,
		&profile.YoutubeHandle,
		&profile.WebsiteURL,
		&profile.PortfolioTags,
		&profile.TotalSales,
		&profile.AverageRating,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func CreateVerificationRequest(ctx context.Context, tx pgx.Tx, artistID uuid.UUID, sampleArtworkURLs []string) (*models.ArtistVerificationRequest, error) {
	if sampleArtworkURLs == nil {
		sampleArtworkURLs = []string{}
	}
	var req models.ArtistVerificationRequest
	err := tx.QueryRow(ctx, `
		INSERT INTO artist_verification_requests (artist_id, status, sample_artwork_urls)
		VALUES ($1, 'pending', $2)
		RETURNING id, artist_id, status, sample_artwork_urls, admin_notes, reviewed_by, reviewed_at, created_at
	`, artistID, sampleArtworkURLs).Scan(
		&req.ID,
		&req.ArtistID,
		&req.Status,
		&req.SampleArtworkURLs,
		&req.AdminNotes,
		&req.ReviewedBy,
		&req.ReviewedAt,
		&req.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &req, nil
}

func HasPendingVerificationRequest(ctx context.Context, tx pgx.Tx, artistID uuid.UUID) (bool, error) {
	var exists bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM artist_verification_requests
			WHERE artist_id = $1 AND status = 'pending'
		)
	`, artistID).Scan(&exists)
	return exists, err
}

func SetArtistProfileVerificationStatus(ctx context.Context, tx pgx.Tx, userID uuid.UUID, status models.VerificationStatus) error {
	_, err := tx.Exec(ctx, `
		UPDATE artist_profiles
		SET verification_status = $2, updated_at = now()
		WHERE user_id = $1
	`, userID, status)
	return err
}

func ListArtistVerificationRequests(ctx context.Context, pool *pgxpool.Pool, artistID uuid.UUID) ([]models.ArtistVerificationRequest, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, artist_id, status, sample_artwork_urls, admin_notes, reviewed_by, reviewed_at, created_at
		FROM artist_verification_requests
		WHERE artist_id = $1
		ORDER BY created_at DESC
	`, artistID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.ArtistVerificationRequest, 0)
	for rows.Next() {
		var req models.ArtistVerificationRequest
		if err := rows.Scan(
			&req.ID,
			&req.ArtistID,
			&req.Status,
			&req.SampleArtworkURLs,
			&req.AdminNotes,
			&req.ReviewedBy,
			&req.ReviewedAt,
			&req.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, req)
	}
	return items, rows.Err()
}

func GetArtistVerificationRequestByID(ctx context.Context, pool *pgxpool.Pool, artistID, requestID uuid.UUID) (*models.ArtistVerificationRequest, error) {
	var req models.ArtistVerificationRequest
	err := pool.QueryRow(ctx, `
		SELECT id, artist_id, status, sample_artwork_urls, admin_notes, reviewed_by, reviewed_at, created_at
		FROM artist_verification_requests
		WHERE id = $1 AND artist_id = $2
	`, requestID, artistID).Scan(
		&req.ID,
		&req.ArtistID,
		&req.Status,
		&req.SampleArtworkURLs,
		&req.AdminNotes,
		&req.ReviewedBy,
		&req.ReviewedAt,
		&req.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &req, nil
}

func GetArtistDashboard(ctx context.Context, pool *pgxpool.Pool, artistID uuid.UUID) (*models.ArtistDashboard, error) {
	var dash models.ArtistDashboard
	err := pool.QueryRow(ctx, `
		SELECT
			COALESCE(ap.verification_status, 'unverified'),
			COALESCE(ap.total_sales, 0),
			ap.average_rating,
			COUNT(a.id) AS total_artworks,
			COUNT(a.id) FILTER (WHERE a.status = 'PUBLISHED') AS published_artworks,
			COUNT(a.id) FILTER (WHERE a.status = 'DRAFT') AS draft_artworks,
			COUNT(a.id) FILTER (WHERE a.status = 'SOLD') AS sold_artworks,
			COUNT(a.id) FILTER (WHERE a.status = 'ARCHIVED') AS archived_artworks,
			COALESCE(SUM(a.view_count), 0) AS total_views,
			COALESCE(SUM(a.favorite_count), 0) AS total_favorites
		FROM users u
		LEFT JOIN artist_profiles ap ON ap.user_id = u.id
		LEFT JOIN artworks a ON a.artist_id = u.id AND a.deleted_at IS NULL
		WHERE u.id = $1
		GROUP BY ap.verification_status, ap.total_sales, ap.average_rating
	`, artistID).Scan(
		&dash.VerificationStatus,
		&dash.TotalSales,
		&dash.AverageRating,
		&dash.TotalArtworks,
		&dash.PublishedArtworks,
		&dash.DraftArtworks,
		&dash.SoldArtworks,
		&dash.ArchivedArtworks,
		&dash.TotalViews,
		&dash.TotalFavorites,
	)
	if err != nil {
		return nil, err
	}
	_ = pool.QueryRow(ctx, `
		SELECT COUNT(DISTINCT o.id)
		FROM orders o
		INNER JOIN order_items oi ON oi.order_id = o.id
		WHERE oi.artist_id = $1 AND o.status IN ('placed', 'preparing')
	`, artistID).Scan(&dash.PendingOrders)
	return &dash, nil
}
