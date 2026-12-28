package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/models"
)

type RefreshTokenRecord struct {
	ID        uuid.UUID
	SubjectID uuid.UUID
	TokenID   uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
}

func DoesUserNameExists(pool *pgxpool.Pool, userName string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var exists bool
	err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE user_name = $1)`, userName).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func UpdateUserGoogleId(pool *pgxpool.Pool, id uuid.UUID, googleID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := pool.Exec(ctx, `
		UPDATE users
		SET google_id = $1, updated_at = now()
		WHERE id = $2
	`, googleID, id)
	return err
}

func CreateUser(pool *pgxpool.Pool, user *models.User) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		INSERT INTO users (email, user_name, name, hashed_password, google_id, avatar_url)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, role, email, user_name, name, avatar_url, phone_number, location, is_active, email_verified_at, created_at, updated_at, deleted_at
	`

	err := pool.QueryRow(ctx, query, user.Email, user.UserName, user.Name, user.HashedPassword, user.GoogleId, user.AvatarUrl).Scan(
		&user.ID,
		&user.Role,
		&user.Email,
		&user.UserName,
		&user.Name,
		&user.AvatarUrl,
		&user.PhoneNumber,
		&user.Location,
		&user.IsActive,
		&user.EmailVerifiedAt,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func GetUserByEmail(pool *pgxpool.Pool, email string) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user models.User
	query := `
		SELECT id, role, email, user_name, name, hashed_password, google_id, avatar_url, phone_number, location, is_active, email_verified_at, created_at, updated_at, deleted_at
		FROM users
		WHERE email = $1 AND deleted_at IS NULL
	`

	err := pool.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Role,
		&user.Email,
		&user.UserName,
		&user.Name,
		&user.HashedPassword,
		&user.GoogleId,
		&user.AvatarUrl,
		&user.PhoneNumber,
		&user.Location,
		&user.IsActive,
		&user.EmailVerifiedAt,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func GetUserByUserName(pool *pgxpool.Pool, userName string) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user models.User
	query := `
		SELECT id, role, email, user_name, name, avatar_url, phone_number, location, is_active, email_verified_at, created_at, updated_at, deleted_at
		FROM users
		WHERE user_name = $1 AND deleted_at IS NULL
	`

	err := pool.QueryRow(ctx, query, userName).Scan(
		&user.ID,
		&user.Role,
		&user.Email,
		&user.UserName,
		&user.Name,
		&user.AvatarUrl,
		&user.PhoneNumber,
		&user.Location,
		&user.IsActive,
		&user.EmailVerifiedAt,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func GetUserByID(pool *pgxpool.Pool, id string) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user models.User
	query := `
		SELECT id, role, email, user_name, name, hashed_password, google_id, avatar_url, phone_number, location, is_active, email_verified_at, created_at, updated_at, deleted_at
		FROM users
		WHERE id = $1 AND deleted_at IS NULL
	`

	err := pool.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Role,
		&user.Email,
		&user.UserName,
		&user.Name,
		&user.HashedPassword,
		&user.GoogleId,
		&user.AvatarUrl,
		&user.PhoneNumber,
		&user.Location,
		&user.IsActive,
		&user.EmailVerifiedAt,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func UpdateUserProfile(
	ctx context.Context,
	pool *pgxpool.Pool,
	userID uuid.UUID,
	name *string,
	avatarURL *string,
	phoneNumber *string,
	location *string,
) (*models.User, error) {
	var user models.User
	query := `
		UPDATE users
		SET
			name = COALESCE($2, name),
			avatar_url = COALESCE($3, avatar_url),
			phone_number = COALESCE($4, phone_number),
			location = COALESCE($5, location),
			updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id, role, email, user_name, name, avatar_url, phone_number, location, is_active, email_verified_at, created_at, updated_at, deleted_at
	`
	err := pool.QueryRow(ctx, query, userID, name, avatarURL, phoneNumber, location).Scan(
		&user.ID,
		&user.Role,
		&user.Email,
		&user.UserName,
		&user.Name,
		&user.AvatarUrl,
		&user.PhoneNumber,
		&user.Location,
		&user.IsActive,
		&user.EmailVerifiedAt,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func UpdateUserPassword(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, hashedPassword string) error {
	_, err := pool.Exec(ctx, `
		UPDATE users
		SET hashed_password = $2, updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL
	`, userID, hashedPassword)
	return err
}

func MarkEmailVerified(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (*models.User, error) {
	var user models.User
	err := pool.QueryRow(ctx, `
		UPDATE users
		SET email_verified_at = COALESCE(email_verified_at, now()), updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id, role, email, user_name, name, avatar_url, phone_number, location, is_active, email_verified_at, created_at, updated_at, deleted_at
	`, userID).Scan(
		&user.ID,
		&user.Role,
		&user.Email,
		&user.UserName,
		&user.Name,
		&user.AvatarUrl,
		&user.PhoneNumber,
		&user.Location,
		&user.IsActive,
		&user.EmailVerifiedAt,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func UpdateUserRole(ctx context.Context, tx pgx.Tx, userID uuid.UUID, role models.UserRole) (*models.User, error) {
	var user models.User
	err := tx.QueryRow(ctx, `
		UPDATE users
		SET role = $2, updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING id, role, email, user_name, name, avatar_url, phone_number, location, is_active, email_verified_at, created_at, updated_at, deleted_at
	`, userID, role).Scan(
		&user.ID,
		&user.Role,
		&user.Email,
		&user.UserName,
		&user.Name,
		&user.AvatarUrl,
		&user.PhoneNumber,
		&user.Location,
		&user.IsActive,
		&user.EmailVerifiedAt,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func CreateRefreshToken(pool *pgxpool.Pool, subjectID uuid.UUID, tokenID, tokenHash, ip, userAgent string, expiresAt time.Time) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := pool.Exec(ctx, `
		INSERT INTO refresh_tokens (subject_id, token_id, token_hash, ip_address, user_agent, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, subjectID, tokenID, tokenHash, ip, userAgent, expiresAt)
	return err
}

func GetRefreshTokenByHash(ctx context.Context, pool *pgxpool.Pool, tokenHash string) (*RefreshTokenRecord, error) {
	var rec RefreshTokenRecord
	err := pool.QueryRow(ctx, `
		SELECT id, subject_id, token_id, token_hash, expires_at, revoked_at
		FROM refresh_tokens
		WHERE token_hash = $1
	`, tokenHash).Scan(
		&rec.ID,
		&rec.SubjectID,
		&rec.TokenID,
		&rec.TokenHash,
		&rec.ExpiresAt,
		&rec.RevokedAt,
	)
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func RevokeRefreshTokenByHash(ctx context.Context, pool *pgxpool.Pool, tokenHash string) (bool, error) {
	tag, err := pool.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = now()
		WHERE token_hash = $1 AND revoked_at IS NULL
	`, tokenHash)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func RevokeAllUserRefreshTokens(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (int64, error) {
	tag, err := pool.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = now()
		WHERE subject_id = $1 AND revoked_at IS NULL
	`, userID)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func CreateOAuthHandoff(pool *pgxpool.Pool, codeHash string, payload any, expiresAt time.Time) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = pool.Exec(ctx, `
		INSERT INTO oauth_handoffs (code_hash, payload, expires_at)
		VALUES ($1, $2, $3)
	`, codeHash, payloadJSON, expiresAt)
	return err
}

func ConsumeOAuthHandoff(pool *pgxpool.Pool, codeHash string) (json.RawMessage, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var payload json.RawMessage
	err := pool.QueryRow(ctx, `
		DELETE FROM oauth_handoffs
		WHERE code_hash = $1 AND consumed_at IS NULL AND expires_at > now()
		RETURNING payload
	`, codeHash).Scan(&payload)
	return payload, err
}
