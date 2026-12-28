package repository

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/models"
)

func LogAdminAction(
	ctx context.Context,
	tx pgx.Tx,
	adminID uuid.UUID,
	actionType string,
	entityType string,
	entityID uuid.UUID,
	metadata any,
) error {
	var raw []byte
	var err error
	if metadata != nil {
		raw, err = json.Marshal(metadata)
		if err != nil {
			return err
		}
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO admin_actions (admin_id, action_type, entity_type, entity_id, metadata)
		VALUES ($1, $2, $3, $4, $5)
	`, adminID, actionType, entityType, entityID, raw)
	return err
}

func ListUsers(ctx context.Context, pool *pgxpool.Pool, role *string, isActive *bool, search *string, limit, offset int) ([]models.User, int64, error) {
	var total int64
	err := pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM users
		WHERE deleted_at IS NULL
		  AND ($1::text IS NULL OR role = $1)
		  AND ($2::bool IS NULL OR is_active = $2)
		  AND ($3::text IS NULL OR name ILIKE '%' || $3 || '%' OR email ILIKE '%' || $3 || '%' OR user_name ILIKE '%' || $3 || '%')
	`, role, isActive, search).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := pool.Query(ctx, `
		SELECT id, role, email, user_name, name, avatar_url, phone_number, location, is_active, email_verified_at, created_at, updated_at, deleted_at
		FROM users
		WHERE deleted_at IS NULL
		  AND ($1::text IS NULL OR role = $1)
		  AND ($2::bool IS NULL OR is_active = $2)
		  AND ($3::text IS NULL OR name ILIKE '%' || $3 || '%' OR email ILIKE '%' || $3 || '%' OR user_name ILIKE '%' || $3 || '%')
		ORDER BY created_at DESC
		LIMIT $4 OFFSET $5
	`, role, isActive, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users := make([]models.User, 0)
	for rows.Next() {
		var u models.User
		if err := rows.Scan(
			&u.ID,
			&u.Role,
			&u.Email,
			&u.UserName,
			&u.Name,
			&u.AvatarUrl,
			&u.PhoneNumber,
			&u.Location,
			&u.IsActive,
			&u.EmailVerifiedAt,
			&u.CreatedAt,
			&u.UpdatedAt,
			&u.DeletedAt,
		); err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}
	return users, total, rows.Err()
}

func UpdateUserActiveStatus(ctx context.Context, tx pgx.Tx, userID uuid.UUID, isActive bool) (*models.User, error) {
	var u models.User
	err := tx.QueryRow(ctx, `
		UPDATE users
		SET is_active = $2, updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id, role, email, user_name, name, avatar_url, phone_number, location, is_active, email_verified_at, created_at, updated_at, deleted_at
	`, userID, isActive).Scan(
		&u.ID,
		&u.Role,
		&u.Email,
		&u.UserName,
		&u.Name,
		&u.AvatarUrl,
		&u.PhoneNumber,
		&u.Location,
		&u.IsActive,
		&u.EmailVerifiedAt,
		&u.CreatedAt,
		&u.UpdatedAt,
		&u.DeletedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func ListVerificationRequests(ctx context.Context, pool *pgxpool.Pool, status *string, limit, offset int) ([]models.ArtistVerificationRequest, int64, error) {
	var total int64
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM artist_verification_requests
		WHERE ($1::text IS NULL OR status = $1)
	`, status).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := pool.Query(ctx, `
		SELECT id, artist_id, status, sample_artwork_urls, admin_notes, reviewed_by, reviewed_at, created_at
		FROM artist_verification_requests
		WHERE ($1::text IS NULL OR status = $1)
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, status, limit, offset)
	if err != nil {
		return nil, 0, err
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
			return nil, 0, err
		}
		items = append(items, req)
	}
	return items, total, rows.Err()
}

func GetVerificationRequestByID(ctx context.Context, pool *pgxpool.Pool, requestID uuid.UUID) (*models.ArtistVerificationRequest, error) {
	var req models.ArtistVerificationRequest
	err := pool.QueryRow(ctx, `
		SELECT id, artist_id, status, sample_artwork_urls, admin_notes, reviewed_by, reviewed_at, created_at
		FROM artist_verification_requests
		WHERE id = $1
	`, requestID).Scan(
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

func ReviewVerificationRequest(
	ctx context.Context,
	tx pgx.Tx,
	requestID uuid.UUID,
	adminID uuid.UUID,
	status models.VerificationStatus,
	adminNotes *string,
) (*models.ArtistVerificationRequest, error) {
	var req models.ArtistVerificationRequest
	err := tx.QueryRow(ctx, `
		UPDATE artist_verification_requests
		SET status = $2, admin_notes = $3, reviewed_by = $4, reviewed_at = now()
		WHERE id = $1 AND status = 'pending'
		RETURNING id, artist_id, status, sample_artwork_urls, admin_notes, reviewed_by, reviewed_at, created_at
	`, requestID, status, adminNotes, adminID).Scan(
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

	if status == models.VerificationApproved {
		_, err = tx.Exec(ctx, `
			UPDATE artist_profiles
			SET
				verification_status = 'approved',
				verified_at = now(),
				verified_by = $2,
				rejection_reason = NULL,
				updated_at = now()
			WHERE user_id = $1
		`, req.ArtistID, adminID)
	} else {
		_, err = tx.Exec(ctx, `
			UPDATE artist_profiles
			SET
				verification_status = 'rejected',
				rejection_reason = $2,
				updated_at = now()
			WHERE user_id = $1
		`, req.ArtistID, adminNotes)
	}
	if err != nil {
		return nil, err
	}
	return &req, nil
}

func ListAllArtworks(ctx context.Context, pool *pgxpool.Pool, status *string, artistID *uuid.UUID, search *string, limit, offset int) ([]models.Artwork, int64, error) {
	var total int64
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM artworks
		WHERE deleted_at IS NULL
		  AND ($1::text IS NULL OR status = $1)
		  AND ($2::uuid IS NULL OR artist_id = $2)
		  AND ($3::text IS NULL OR title ILIKE '%' || $3 || '%' OR description ILIKE '%' || $3 || '%')
	`, status, artistID, search).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := pool.Query(ctx, `
		SELECT
			id, artist_id, title, slug, description, price, currency, medium, style,
			status, is_featured, view_count, favorite_count, created_at, updated_at, deleted_at
		FROM artworks
		WHERE deleted_at IS NULL
		  AND ($1::text IS NULL OR status = $1)
		  AND ($2::uuid IS NULL OR artist_id = $2)
		  AND ($3::text IS NULL OR title ILIKE '%' || $3 || '%' OR description ILIKE '%' || $3 || '%')
		ORDER BY created_at DESC
		LIMIT $4 OFFSET $5
	`, status, artistID, search, limit, offset)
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

func AdminUpdateArtworkStatus(ctx context.Context, tx pgx.Tx, artworkID uuid.UUID, status models.Status) (*models.Artwork, error) {
	var a models.Artwork
	err := tx.QueryRow(ctx, `
		UPDATE artworks
		SET status = $2, updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING
			id, artist_id, title, slug, description, price, currency, medium, style,
			status, is_featured, view_count, favorite_count, created_at, updated_at, deleted_at
	`, artworkID, status).Scan(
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
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func ListAdminActions(ctx context.Context, pool *pgxpool.Pool, adminID *uuid.UUID, entityType *string, limit, offset int) ([]models.AdminAction, int64, error) {
	var total int64
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM admin_actions
		WHERE ($1::uuid IS NULL OR admin_id = $1)
		  AND ($2::text IS NULL OR entity_type = $2)
	`, adminID, entityType).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := pool.Query(ctx, `
		SELECT id, admin_id, action_type, entity_type, entity_id, metadata, created_at
		FROM admin_actions
		WHERE ($1::uuid IS NULL OR admin_id = $1)
		  AND ($2::text IS NULL OR entity_type = $2)
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4
	`, adminID, entityType, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	actions := make([]models.AdminAction, 0)
	for rows.Next() {
		var a models.AdminAction
		if err := rows.Scan(&a.ID, &a.AdminID, &a.ActionType, &a.EntityType, &a.EntityID, &a.Metadata, &a.CreatedAt); err != nil {
			return nil, 0, err
		}
		actions = append(actions, a)
	}
	return actions, total, rows.Err()
}
