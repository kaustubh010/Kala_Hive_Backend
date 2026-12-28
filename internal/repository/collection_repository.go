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

// ---------- Artist Collections ----------

func CreateCollection(ctx context.Context, pool *pgxpool.Pool, artistID uuid.UUID, name, slug string, description, coverImageURL *string, isPublic bool) (*models.Collection, error) {
	var c models.Collection
	err := pool.QueryRow(ctx, `
		INSERT INTO collections (artist_id, name, slug, description, cover_image_url, is_public)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, artist_id, name, slug, description, cover_image_url, is_public, created_at, updated_at
	`, artistID, name, slug, description, coverImageURL, isPublic).Scan(
		&c.ID, &c.ArtistID, &c.Name, &c.Slug, &c.Description, &c.CoverImageURL, &c.IsPublic, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func ListArtistCollections(ctx context.Context, pool *pgxpool.Pool, artistID uuid.UUID) ([]models.Collection, error) {
	rows, err := pool.Query(ctx, `
		SELECT
			c.id, c.artist_id, c.name, c.slug, c.description, c.cover_image_url, c.is_public,
			COUNT(ca.artwork_id) AS artwork_count,
			c.created_at, c.updated_at
		FROM collections c
		LEFT JOIN collection_artworks ca ON ca.collection_id = c.id
		WHERE c.artist_id = $1
		GROUP BY c.id
		ORDER BY c.created_at DESC
	`, artistID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.Collection, 0)
	for rows.Next() {
		var c models.Collection
		if err := rows.Scan(
			&c.ID, &c.ArtistID, &c.Name, &c.Slug, &c.Description, &c.CoverImageURL, &c.IsPublic,
			&c.ArtworkCount, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func GetArtistCollectionByID(ctx context.Context, pool *pgxpool.Pool, artistID, collectionID uuid.UUID) (*models.Collection, error) {
	var c models.Collection
	err := pool.QueryRow(ctx, `
		SELECT
			c.id, c.artist_id, c.name, c.slug, c.description, c.cover_image_url, c.is_public,
			COUNT(ca.artwork_id) AS artwork_count,
			c.created_at, c.updated_at
		FROM collections c
		LEFT JOIN collection_artworks ca ON ca.collection_id = c.id
		WHERE c.id = $1 AND c.artist_id = $2
		GROUP BY c.id
	`, collectionID, artistID).Scan(
		&c.ID, &c.ArtistID, &c.Name, &c.Slug, &c.Description, &c.CoverImageURL, &c.IsPublic,
		&c.ArtworkCount, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func UpdateCollection(ctx context.Context, pool *pgxpool.Pool, artistID, collectionID uuid.UUID, name, description, coverImageURL *string, isPublic *bool) (*models.Collection, error) {
	var c models.Collection
	err := pool.QueryRow(ctx, `
		UPDATE collections
		SET
			name = COALESCE($3, name),
			description = COALESCE($4, description),
			cover_image_url = COALESCE($5, cover_image_url),
			is_public = COALESCE($6, is_public),
			updated_at = now()
		WHERE id = $1 AND artist_id = $2
		RETURNING id, artist_id, name, slug, description, cover_image_url, is_public, created_at, updated_at
	`, collectionID, artistID, name, description, coverImageURL, isPublic).Scan(
		&c.ID, &c.ArtistID, &c.Name, &c.Slug, &c.Description, &c.CoverImageURL, &c.IsPublic, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func DeleteCollection(ctx context.Context, pool *pgxpool.Pool, artistID, collectionID uuid.UUID) (bool, error) {
	tag, err := pool.Exec(ctx, `DELETE FROM collections WHERE id = $1 AND artist_id = $2`, collectionID, artistID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func ValidateArtistOwnsArtworks(ctx context.Context, tx pgx.Tx, artistID uuid.UUID, artworkIDs []uuid.UUID) error {
	if len(artworkIDs) == 0 {
		return nil
	}
	rows, err := tx.Query(ctx, `
		SELECT id, artist_id
		FROM artworks
		WHERE id = ANY($1) AND deleted_at IS NULL
	`, artworkIDs)
	if err != nil {
		return err
	}
	defer rows.Close()

	owners := make(map[uuid.UUID]uuid.UUID, len(artworkIDs))
	for rows.Next() {
		var id, owner uuid.UUID
		if err := rows.Scan(&id, &owner); err != nil {
			return err
		}
		owners[id] = owner
	}
	if err := rows.Err(); err != nil {
		return err
	}

	var missing, notOwned []string
	for _, id := range artworkIDs {
		owner, ok := owners[id]
		if !ok {
			missing = append(missing, id.String())
		} else if owner != artistID {
			notOwned = append(notOwned, id.String())
		}
	}
	if len(missing) > 0 && len(notOwned) > 0 {
		return response.BadRequest(fmt.Sprintf("artwork(s) not found: %s; artwork(s) not owned by you: %s", strings.Join(missing, ", "), strings.Join(notOwned, ", ")))
	}
	if len(missing) > 0 {
		return response.BadRequest(fmt.Sprintf("artwork(s) not found: %s", strings.Join(missing, ", ")))
	}
	if len(notOwned) > 0 {
		return response.Forbidden(fmt.Sprintf("artwork(s) do not belong to the current artist: %s", strings.Join(notOwned, ", ")))
	}
	return nil
}

type CollectionArtworkOrder struct {
	ArtworkID    uuid.UUID
	DisplayOrder int
}

func UpsertCollectionArtworks(ctx context.Context, tx pgx.Tx, collectionID uuid.UUID, items []CollectionArtworkOrder) error {
	for _, item := range items {
		if _, err := tx.Exec(ctx, `
			INSERT INTO collection_artworks (collection_id, artwork_id, display_order)
			VALUES ($1, $2, $3)
			ON CONFLICT (collection_id, artwork_id) DO UPDATE SET display_order = EXCLUDED.display_order
		`, collectionID, item.ArtworkID, item.DisplayOrder); err != nil {
			return err
		}
	}
	return nil
}

func RemoveCollectionArtwork(ctx context.Context, pool *pgxpool.Pool, artistID, collectionID, artworkID uuid.UUID) (bool, error) {
	tag, err := pool.Exec(ctx, `
		DELETE FROM collection_artworks ca
		USING collections c
		WHERE ca.collection_id = c.id
		  AND ca.collection_id = $1
		  AND ca.artwork_id = $2
		  AND c.artist_id = $3
	`, collectionID, artworkID, artistID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func FetchCollectionArtworks(ctx context.Context, pool *pgxpool.Pool, collectionID uuid.UUID, publishedOnly bool) ([]models.CollectionArtworkItem, error) {
	query := `
		SELECT
			a.id, a.artist_id, a.title, a.slug, a.description, a.price, a.currency, a.medium, a.style,
			a.status, a.is_featured, a.view_count, a.favorite_count, a.created_at, a.updated_at, a.deleted_at,
			ca.display_order
		FROM collection_artworks ca
		INNER JOIN artworks a ON a.id = ca.artwork_id
		WHERE ca.collection_id = $1
		  AND a.deleted_at IS NULL
		  AND ($2::bool = false OR a.status = 'PUBLISHED')
		ORDER BY ca.display_order ASC, a.created_at DESC
	`
	rows, err := pool.Query(ctx, query, collectionID, publishedOnly)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.CollectionArtworkItem, 0)
	for rows.Next() {
		var item models.CollectionArtworkItem
		if err := rows.Scan(
			&item.ID, &item.ArtistId, &item.Title, &item.Slug, &item.Description, &item.Price,
			&item.Currency, &item.Medium, &item.Style, &item.Status, &item.IsFeatured,
			&item.ViewCount, &item.FavoriteCount, &item.CreatedAt, &item.UpdatedAt, &item.DeletedAt,
			&item.DisplayOrder,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range items {
		tags, err := FetchArtworkTags(ctx, pool, items[i].ID)
		if err != nil {
			return nil, err
		}
		images, err := FetchArtworkImages(ctx, pool, items[i].ID)
		if err != nil {
			return nil, err
		}
		items[i].Tags = tags
		items[i].Images = images
	}
	return items, nil
}

// ---------- Public Discovery ----------

type ArtworkSearchFilter struct {
	Query          *string
	MinPrice       *int64
	MaxPrice       *int64
	Style          *string
	Medium         *string
	ArtistID       *uuid.UUID
	ArtistUserName *string
	CollectionSlug *string
	TagSlugs       []string
	TagIDs         []uuid.UUID
	Availability   *string // PUBLISHED, SOLD, all
	FeaturedOnly   *bool
	Sort           string // price_asc, price_desc, newest, popularity, recently_added
	Limit          int
	Offset         int
}

func SearchPublicArtworks(ctx context.Context, pool *pgxpool.Pool, f ArtworkSearchFilter) ([]models.PublicArtwork, int64, error) {
	where := []string{"a.deleted_at IS NULL"}
	args := make([]any, 0)
	argIdx := 1

	if f.Availability == nil || *f.Availability == "" || strings.ToUpper(*f.Availability) == "AVAILABLE" || strings.ToUpper(*f.Availability) == "PUBLISHED" {
		where = append(where, "a.status = 'PUBLISHED'")
	} else if strings.ToUpper(*f.Availability) == "SOLD" {
		where = append(where, "a.status = 'SOLD'")
	} else {
		where = append(where, "a.status IN ('PUBLISHED', 'SOLD')")
	}

	if f.Query != nil && *f.Query != "" {
		where = append(where, fmt.Sprintf("(a.search_vector @@ plainto_tsquery('english', $%d) OR a.title ILIKE '%%' || $%d || '%%' OR u.name ILIKE '%%' || $%d || '%%' OR u.user_name ILIKE '%%' || $%d || '%%')", argIdx, argIdx, argIdx, argIdx))
		args = append(args, *f.Query)
		argIdx++
	}
	if f.MinPrice != nil {
		where = append(where, fmt.Sprintf("a.price >= $%d", argIdx))
		args = append(args, *f.MinPrice)
		argIdx++
	}
	if f.MaxPrice != nil {
		where = append(where, fmt.Sprintf("a.price <= $%d", argIdx))
		args = append(args, *f.MaxPrice)
		argIdx++
	}
	if f.Style != nil && *f.Style != "" {
		where = append(where, fmt.Sprintf("LOWER(a.style) = LOWER($%d)", argIdx))
		args = append(args, *f.Style)
		argIdx++
	}
	if f.Medium != nil && *f.Medium != "" {
		where = append(where, fmt.Sprintf("LOWER(a.medium) = LOWER($%d)", argIdx))
		args = append(args, *f.Medium)
		argIdx++
	}
	if f.ArtistID != nil {
		where = append(where, fmt.Sprintf("a.artist_id = $%d", argIdx))
		args = append(args, *f.ArtistID)
		argIdx++
	}
	if f.ArtistUserName != nil && *f.ArtistUserName != "" {
		where = append(where, fmt.Sprintf("LOWER(u.user_name) = LOWER($%d)", argIdx))
		args = append(args, *f.ArtistUserName)
		argIdx++
	}
	if f.CollectionSlug != nil && *f.CollectionSlug != "" {
		where = append(where, fmt.Sprintf(`EXISTS (
			SELECT 1 FROM collection_artworks ca
			INNER JOIN collections c ON c.id = ca.collection_id
			WHERE ca.artwork_id = a.id AND c.slug = $%d AND c.is_public = true
		)`, argIdx))
		args = append(args, *f.CollectionSlug)
		argIdx++
	}
	if len(f.TagSlugs) > 0 {
		where = append(where, fmt.Sprintf(`EXISTS (
			SELECT 1 FROM artwork_tags at
			INNER JOIN tags t ON t.id = at.tag_id
			WHERE at.artwork_id = a.id AND t.slug = ANY($%d)
		)`, argIdx))
		args = append(args, f.TagSlugs)
		argIdx++
	}
	if len(f.TagIDs) > 0 {
		where = append(where, fmt.Sprintf(`EXISTS (
			SELECT 1 FROM artwork_tags at
			WHERE at.artwork_id = a.id AND at.tag_id = ANY($%d)
		)`, argIdx))
		args = append(args, f.TagIDs)
		argIdx++
	}
	if f.FeaturedOnly != nil && *f.FeaturedOnly {
		where = append(where, "a.is_featured = true")
	}

	whereSQL := strings.Join(where, " AND ")

	var total int64
	countSQL := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM artworks a
		INNER JOIN users u ON u.id = a.artist_id
		WHERE %s
	`, whereSQL)
	if err := pool.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	orderBy := "a.created_at DESC"
	switch strings.ToLower(f.Sort) {
	case "price_asc":
		orderBy = "a.price ASC NULLS LAST, a.created_at DESC"
	case "price_desc":
		orderBy = "a.price DESC NULLS LAST, a.created_at DESC"
	case "popularity":
		orderBy = "(a.favorite_count * 3 + a.view_count) DESC, a.created_at DESC"
	case "newest", "recently_added", "":
		orderBy = "a.created_at DESC"
	}

	listArgs := append(append([]any{}, args...), f.Limit, f.Offset)
	listSQL := fmt.Sprintf(`
		SELECT
			a.id, a.artist_id, a.title, a.slug, a.description, a.price, a.currency, a.medium, a.style,
			a.status, a.is_featured, a.view_count, a.favorite_count, a.created_at, a.updated_at, a.deleted_at,
			u.id, u.name, u.user_name, u.avatar_url, u.location,
			COALESCE(ap.verification_status, 'unverified'), ap.bio, ap.cover_image_url,
			ap.instagram_handle, ap.youtube_handle, ap.website_url,
			COALESCE(ap.portfolio_tags, '{}'), COALESCE(ap.total_sales, 0), ap.average_rating
		FROM artworks a
		INNER JOIN users u ON u.id = a.artist_id
		LEFT JOIN artist_profiles ap ON ap.user_id = u.id
		WHERE %s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, whereSQL, orderBy, argIdx, argIdx+1)

	rows, err := pool.Query(ctx, listSQL, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	results := make([]models.PublicArtwork, 0)
	for rows.Next() {
		var pa models.PublicArtwork
		var artist models.PublicArtistSummary
		if err := rows.Scan(
			&pa.ID, &pa.ArtistId, &pa.Title, &pa.Slug, &pa.Description, &pa.Price, &pa.Currency,
			&pa.Medium, &pa.Style, &pa.Status, &pa.IsFeatured, &pa.ViewCount, &pa.FavoriteCount,
			&pa.CreatedAt, &pa.UpdatedAt, &pa.DeletedAt,
			&artist.ID, &artist.Name, &artist.UserName, &artist.AvatarURL, &artist.Location,
			&artist.VerificationStatus, &artist.Bio, &artist.CoverImageURL,
			&artist.InstagramHandle, &artist.YoutubeHandle, &artist.WebsiteURL,
			&artist.PortfolioTags, &artist.TotalSales, &artist.AverageRating,
		); err != nil {
			return nil, 0, err
		}
		pa.Artist = &artist
		results = append(results, pa)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	for i := range results {
		tags, err := FetchArtworkTags(ctx, pool, results[i].ID)
		if err != nil {
			return nil, 0, err
		}
		images, err := FetchArtworkImages(ctx, pool, results[i].ID)
		if err != nil {
			return nil, 0, err
		}
		results[i].Tags = tags
		results[i].Images = images
	}
	return results, total, nil
}

func GetPublicArtworkBySlug(ctx context.Context, pool *pgxpool.Pool, slug string, incrementView bool) (*models.PublicArtwork, error) {
	var pa models.PublicArtwork
	var artist models.PublicArtistSummary
	err := pool.QueryRow(ctx, `
		SELECT
			a.id, a.artist_id, a.title, a.slug, a.description, a.price, a.currency, a.medium, a.style,
			a.status, a.is_featured, a.view_count, a.favorite_count, a.created_at, a.updated_at, a.deleted_at,
			u.id, u.name, u.user_name, u.avatar_url, u.location,
			COALESCE(ap.verification_status, 'unverified'), ap.bio, ap.cover_image_url,
			ap.instagram_handle, ap.youtube_handle, ap.website_url,
			COALESCE(ap.portfolio_tags, '{}'), COALESCE(ap.total_sales, 0), ap.average_rating
		FROM artworks a
		INNER JOIN users u ON u.id = a.artist_id
		LEFT JOIN artist_profiles ap ON ap.user_id = u.id
		WHERE a.slug = $1 AND a.status IN ('PUBLISHED', 'SOLD') AND a.deleted_at IS NULL
	`, slug).Scan(
		&pa.ID, &pa.ArtistId, &pa.Title, &pa.Slug, &pa.Description, &pa.Price, &pa.Currency,
		&pa.Medium, &pa.Style, &pa.Status, &pa.IsFeatured, &pa.ViewCount, &pa.FavoriteCount,
		&pa.CreatedAt, &pa.UpdatedAt, &pa.DeletedAt,
		&artist.ID, &artist.Name, &artist.UserName, &artist.AvatarURL, &artist.Location,
		&artist.VerificationStatus, &artist.Bio, &artist.CoverImageURL,
		&artist.InstagramHandle, &artist.YoutubeHandle, &artist.WebsiteURL,
		&artist.PortfolioTags, &artist.TotalSales, &artist.AverageRating,
	)
	if err != nil {
		return nil, err
	}
	if incrementView {
		if _, err := pool.Exec(ctx, `UPDATE artworks SET view_count = view_count + 1 WHERE id = $1`, pa.ID); err == nil {
			pa.ViewCount++
		}
	}
	pa.Artist = &artist
	tags, err := FetchArtworkTags(ctx, pool, pa.ID)
	if err != nil {
		return nil, err
	}
	images, err := FetchArtworkImages(ctx, pool, pa.ID)
	if err != nil {
		return nil, err
	}
	pa.Tags = tags
	pa.Images = images
	return &pa, nil
}

func ListPublicArtists(ctx context.Context, pool *pgxpool.Pool, search *string, limit, offset int) ([]models.PublicArtistSummary, int64, error) {
	var total int64
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM users u
		INNER JOIN artist_profiles ap ON ap.user_id = u.id
		WHERE u.role = 'ARTIST' AND u.is_active = true AND u.deleted_at IS NULL
		  AND ap.verification_status = 'approved'
		  AND ($1::text IS NULL OR u.name ILIKE '%' || $1 || '%' OR u.user_name ILIKE '%' || $1 || '%' OR COALESCE(ap.bio, '') ILIKE '%' || $1 || '%')
	`, search).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := pool.Query(ctx, `
		SELECT
			u.id, u.name, u.user_name, u.avatar_url, u.location,
			ap.verification_status, ap.bio, ap.cover_image_url,
			ap.instagram_handle, ap.youtube_handle, ap.website_url,
			COALESCE(ap.portfolio_tags, '{}'), ap.total_sales, ap.average_rating
		FROM users u
		INNER JOIN artist_profiles ap ON ap.user_id = u.id
		WHERE u.role = 'ARTIST' AND u.is_active = true AND u.deleted_at IS NULL
		  AND ap.verification_status = 'approved'
		  AND ($1::text IS NULL OR u.name ILIKE '%' || $1 || '%' OR u.user_name ILIKE '%' || $1 || '%' OR COALESCE(ap.bio, '') ILIKE '%' || $1 || '%')
		ORDER BY ap.total_sales DESC, u.created_at DESC
		LIMIT $2 OFFSET $3
	`, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]models.PublicArtistSummary, 0)
	for rows.Next() {
		var a models.PublicArtistSummary
		if err := rows.Scan(
			&a.ID, &a.Name, &a.UserName, &a.AvatarURL, &a.Location,
			&a.VerificationStatus, &a.Bio, &a.CoverImageURL,
			&a.InstagramHandle, &a.YoutubeHandle, &a.WebsiteURL,
			&a.PortfolioTags, &a.TotalSales, &a.AverageRating,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, a)
	}
	return items, total, rows.Err()
}

func GetPublicArtistByUserName(ctx context.Context, pool *pgxpool.Pool, userName string) (*models.PublicArtistSummary, error) {
	var a models.PublicArtistSummary
	err := pool.QueryRow(ctx, `
		SELECT
			u.id, u.name, u.user_name, u.avatar_url, u.location,
			ap.verification_status, ap.bio, ap.cover_image_url,
			ap.instagram_handle, ap.youtube_handle, ap.website_url,
			COALESCE(ap.portfolio_tags, '{}'), ap.total_sales, ap.average_rating
		FROM users u
		INNER JOIN artist_profiles ap ON ap.user_id = u.id
		WHERE LOWER(u.user_name) = LOWER($1)
		  AND u.role = 'ARTIST' AND u.is_active = true AND u.deleted_at IS NULL
		  AND ap.verification_status = 'approved'
	`, userName).Scan(
		&a.ID, &a.Name, &a.UserName, &a.AvatarURL, &a.Location,
		&a.VerificationStatus, &a.Bio, &a.CoverImageURL,
		&a.InstagramHandle, &a.YoutubeHandle, &a.WebsiteURL,
		&a.PortfolioTags, &a.TotalSales, &a.AverageRating,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func ListPublicCollections(ctx context.Context, pool *pgxpool.Pool, search *string, artistID *uuid.UUID, limit, offset int) ([]models.Collection, int64, error) {
	var total int64
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM collections c
		WHERE c.is_public = true
		  AND ($1::uuid IS NULL OR c.artist_id = $1)
		  AND ($2::text IS NULL OR c.name ILIKE '%' || $2 || '%' OR COALESCE(c.description, '') ILIKE '%' || $2 || '%')
	`, artistID, search).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := pool.Query(ctx, `
		SELECT
			c.id, c.artist_id, c.name, c.slug, c.description, c.cover_image_url, c.is_public,
			COUNT(ca.artwork_id) AS artwork_count,
			c.created_at, c.updated_at
		FROM collections c
		LEFT JOIN collection_artworks ca ON ca.collection_id = c.id
		WHERE c.is_public = true
		  AND ($1::uuid IS NULL OR c.artist_id = $1)
		  AND ($2::text IS NULL OR c.name ILIKE '%' || $2 || '%' OR COALESCE(c.description, '') ILIKE '%' || $2 || '%')
		GROUP BY c.id
		ORDER BY c.created_at DESC
		LIMIT $3 OFFSET $4
	`, artistID, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]models.Collection, 0)
	for rows.Next() {
		var c models.Collection
		if err := rows.Scan(
			&c.ID, &c.ArtistID, &c.Name, &c.Slug, &c.Description, &c.CoverImageURL, &c.IsPublic,
			&c.ArtworkCount, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, c)
	}
	return items, total, rows.Err()
}

func GetPublicCollectionBySlug(ctx context.Context, pool *pgxpool.Pool, slug string) (*models.Collection, *models.PublicArtistSummary, error) {
	var c models.Collection
	var a models.PublicArtistSummary
	err := pool.QueryRow(ctx, `
		SELECT
			c.id, c.artist_id, c.name, c.slug, c.description, c.cover_image_url, c.is_public, c.created_at, c.updated_at,
			u.id, u.name, u.user_name, u.avatar_url, u.location,
			COALESCE(ap.verification_status, 'unverified'), ap.bio, ap.cover_image_url,
			ap.instagram_handle, ap.youtube_handle, ap.website_url,
			COALESCE(ap.portfolio_tags, '{}'), COALESCE(ap.total_sales, 0), ap.average_rating
		FROM collections c
		INNER JOIN users u ON u.id = c.artist_id
		LEFT JOIN artist_profiles ap ON ap.user_id = u.id
		WHERE c.slug = $1 AND c.is_public = true
	`, slug).Scan(
		&c.ID, &c.ArtistID, &c.Name, &c.Slug, &c.Description, &c.CoverImageURL, &c.IsPublic, &c.CreatedAt, &c.UpdatedAt,
		&a.ID, &a.Name, &a.UserName, &a.AvatarURL, &a.Location,
		&a.VerificationStatus, &a.Bio, &a.CoverImageURL,
		&a.InstagramHandle, &a.YoutubeHandle, &a.WebsiteURL,
		&a.PortfolioTags, &a.TotalSales, &a.AverageRating,
	)
	if err != nil {
		return nil, nil, err
	}
	return &c, &a, nil
}

// ---------- Featured Content ----------

func ListFeaturedItemsAdmin(ctx context.Context, pool *pgxpool.Pool, itemType *string, isActive *bool, limit, offset int) ([]models.FeaturedItem, int64, error) {
	var total int64
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM featured_items
		WHERE ($1::text IS NULL OR item_type = $1)
		  AND ($2::bool IS NULL OR is_active = $2)
	`, itemType, isActive).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := pool.Query(ctx, `
		SELECT id, item_type, item_id, position, starts_at, ends_at, is_active, created_by, created_at
		FROM featured_items
		WHERE ($1::text IS NULL OR item_type = $1)
		  AND ($2::bool IS NULL OR is_active = $2)
		ORDER BY position ASC, created_at DESC
		LIMIT $3 OFFSET $4
	`, itemType, isActive, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]models.FeaturedItem, 0)
	for rows.Next() {
		var fi models.FeaturedItem
		if err := rows.Scan(&fi.ID, &fi.ItemType, &fi.ItemID, &fi.Position, &fi.StartsAt, &fi.EndsAt, &fi.IsActive, &fi.CreatedBy, &fi.CreatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, fi)
	}
	return items, total, rows.Err()
}

func CreateFeaturedItem(ctx context.Context, tx pgx.Tx, itemType models.FeaturedItemType, itemID uuid.UUID, position int, startsAt, endsAt *time.Time, isActive bool, createdBy uuid.UUID) (*models.FeaturedItem, error) {
	var exists bool
	if itemType == models.FeaturedTypeArtist {
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1 AND role = 'ARTIST' AND deleted_at IS NULL)`, itemID).Scan(&exists); err != nil {
			return nil, err
		}
		if !exists {
			return nil, response.BadRequest(fmt.Sprintf("artist with id '%s' not found", itemID))
		}
	} else {
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM artworks WHERE id = $1 AND deleted_at IS NULL)`, itemID).Scan(&exists); err != nil {
			return nil, err
		}
		if !exists {
			return nil, response.BadRequest(fmt.Sprintf("artwork with id '%s' not found", itemID))
		}
	}

	var fi models.FeaturedItem
	err := tx.QueryRow(ctx, `
		INSERT INTO featured_items (item_type, item_id, position, starts_at, ends_at, is_active, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, item_type, item_id, position, starts_at, ends_at, is_active, created_by, created_at
	`, itemType, itemID, position, startsAt, endsAt, isActive, createdBy).Scan(
		&fi.ID, &fi.ItemType, &fi.ItemID, &fi.Position, &fi.StartsAt, &fi.EndsAt, &fi.IsActive, &fi.CreatedBy, &fi.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if itemType == models.FeaturedTypeArtwork && isActive {
		if _, err := tx.Exec(ctx, `UPDATE artworks SET is_featured = true, updated_at = now() WHERE id = $1`, itemID); err != nil {
			return nil, err
		}
	}
	return &fi, nil
}

func UpdateFeaturedItem(ctx context.Context, tx pgx.Tx, id uuid.UUID, position *int, startsAt, endsAt *time.Time, isActive *bool) (*models.FeaturedItem, error) {
	var fi models.FeaturedItem
	err := tx.QueryRow(ctx, `
		UPDATE featured_items
		SET
			position = COALESCE($2, position),
			starts_at = COALESCE($3, starts_at),
			ends_at = COALESCE($4, ends_at),
			is_active = COALESCE($5, is_active)
		WHERE id = $1
		RETURNING id, item_type, item_id, position, starts_at, ends_at, is_active, created_by, created_at
	`, id, position, startsAt, endsAt, isActive).Scan(
		&fi.ID, &fi.ItemType, &fi.ItemID, &fi.Position, &fi.StartsAt, &fi.EndsAt, &fi.IsActive, &fi.CreatedBy, &fi.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if fi.ItemType == models.FeaturedTypeArtwork {
		if _, err := tx.Exec(ctx, `UPDATE artworks SET is_featured = $2, updated_at = now() WHERE id = $1`, fi.ItemID, fi.IsActive); err != nil {
			return nil, err
		}
	}
	return &fi, nil
}

func DeleteFeaturedItem(ctx context.Context, tx pgx.Tx, id uuid.UUID) (*models.FeaturedItem, error) {
	var fi models.FeaturedItem
	err := tx.QueryRow(ctx, `
		DELETE FROM featured_items WHERE id = $1
		RETURNING id, item_type, item_id, position, starts_at, ends_at, is_active, created_by, created_at
	`, id).Scan(
		&fi.ID, &fi.ItemType, &fi.ItemID, &fi.Position, &fi.StartsAt, &fi.EndsAt, &fi.IsActive, &fi.CreatedBy, &fi.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("featured item not found")
		}
		return nil, err
	}
	if fi.ItemType == models.FeaturedTypeArtwork {
		if _, err := tx.Exec(ctx, `
			UPDATE artworks SET is_featured = EXISTS(
				SELECT 1 FROM featured_items WHERE item_type = 'artwork' AND item_id = $1 AND is_active = true
			), updated_at = now()
			WHERE id = $1
		`, fi.ItemID); err != nil {
			return nil, err
		}
	}
	return &fi, nil
}

func GetActiveFeaturedPublic(ctx context.Context, pool *pgxpool.Pool) (*models.FeaturedPublicResponse, error) {
	res := &models.FeaturedPublicResponse{
		Artists:  make([]models.PublicArtistSummary, 0),
		Artworks: make([]models.PublicArtwork, 0),
	}

	artistRows, err := pool.Query(ctx, `
		SELECT
			u.id, u.name, u.user_name, u.avatar_url, u.location,
			COALESCE(ap.verification_status, 'unverified'), ap.bio, ap.cover_image_url,
			ap.instagram_handle, ap.youtube_handle, ap.website_url,
			COALESCE(ap.portfolio_tags, '{}'), COALESCE(ap.total_sales, 0), ap.average_rating
		FROM featured_items fi
		INNER JOIN users u ON u.id = fi.item_id
		LEFT JOIN artist_profiles ap ON ap.user_id = u.id
		WHERE fi.item_type = 'artist'
		  AND fi.is_active = true
		  AND (fi.starts_at IS NULL OR fi.starts_at <= now())
		  AND (fi.ends_at IS NULL OR fi.ends_at >= now())
		  AND u.is_active = true AND u.deleted_at IS NULL
		ORDER BY fi.position ASC, fi.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer artistRows.Close()

	for artistRows.Next() {
		var a models.PublicArtistSummary
		if err := artistRows.Scan(
			&a.ID, &a.Name, &a.UserName, &a.AvatarURL, &a.Location,
			&a.VerificationStatus, &a.Bio, &a.CoverImageURL,
			&a.InstagramHandle, &a.YoutubeHandle, &a.WebsiteURL,
			&a.PortfolioTags, &a.TotalSales, &a.AverageRating,
		); err != nil {
			return nil, err
		}
		res.Artists = append(res.Artists, a)
	}
	if err := artistRows.Err(); err != nil {
		return nil, err
	}

	artworkRows, err := pool.Query(ctx, `
		SELECT
			a.id, a.artist_id, a.title, a.slug, a.description, a.price, a.currency, a.medium, a.style,
			a.status, a.is_featured, a.view_count, a.favorite_count, a.created_at, a.updated_at, a.deleted_at,
			u.id, u.name, u.user_name, u.avatar_url, u.location,
			COALESCE(ap.verification_status, 'unverified'), ap.bio, ap.cover_image_url,
			ap.instagram_handle, ap.youtube_handle, ap.website_url,
			COALESCE(ap.portfolio_tags, '{}'), COALESCE(ap.total_sales, 0), ap.average_rating
		FROM featured_items fi
		INNER JOIN artworks a ON a.id = fi.item_id
		INNER JOIN users u ON u.id = a.artist_id
		LEFT JOIN artist_profiles ap ON ap.user_id = u.id
		WHERE fi.item_type = 'artwork'
		  AND fi.is_active = true
		  AND (fi.starts_at IS NULL OR fi.starts_at <= now())
		  AND (fi.ends_at IS NULL OR fi.ends_at >= now())
		  AND a.status = 'PUBLISHED' AND a.deleted_at IS NULL
		ORDER BY fi.position ASC, fi.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer artworkRows.Close()

	for artworkRows.Next() {
		var pa models.PublicArtwork
		var artist models.PublicArtistSummary
		if err := artworkRows.Scan(
			&pa.ID, &pa.ArtistId, &pa.Title, &pa.Slug, &pa.Description, &pa.Price, &pa.Currency,
			&pa.Medium, &pa.Style, &pa.Status, &pa.IsFeatured, &pa.ViewCount, &pa.FavoriteCount,
			&pa.CreatedAt, &pa.UpdatedAt, &pa.DeletedAt,
			&artist.ID, &artist.Name, &artist.UserName, &artist.AvatarURL, &artist.Location,
			&artist.VerificationStatus, &artist.Bio, &artist.CoverImageURL,
			&artist.InstagramHandle, &artist.YoutubeHandle, &artist.WebsiteURL,
			&artist.PortfolioTags, &artist.TotalSales, &artist.AverageRating,
		); err != nil {
			return nil, err
		}
		pa.Artist = &artist
		res.Artworks = append(res.Artworks, pa)
	}
	if err := artworkRows.Err(); err != nil {
		return nil, err
	}

	for i := range res.Artworks {
		tags, err := FetchArtworkTags(ctx, pool, res.Artworks[i].ID)
		if err != nil {
			return nil, err
		}
		images, err := FetchArtworkImages(ctx, pool, res.Artworks[i].ID)
		if err != nil {
			return nil, err
		}
		res.Artworks[i].Tags = tags
		res.Artworks[i].Images = images
	}
	return res, nil
}
