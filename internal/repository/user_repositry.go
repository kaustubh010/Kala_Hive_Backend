package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/models"
)

func DoesUserNameExists(pool *pgxpool.Pool, userName string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		SELECT EXISTS(SELECT 1 FROM users WHERE user_name = $1)
	`

	var exists bool
	err := pool.QueryRow(ctx, query, userName).Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func UpdateUserGoogleId(pool *pgxpool.Pool, id uuid.UUID, googleID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		UPDATE users
		SET google_id = $1
		WHERE id = $2
	`

	_, err := pool.Exec(ctx, query, googleID, id)
	return err
}

func CreateUser(pool *pgxpool.Pool, user *models.User) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		INSERT INTO users (email, user_name, name, hashed_password, google_id, avatar_url)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, role, email, user_name, name, avatar_url, phone_number, is_active, created_at, updated_at, deleted_at
	`

	err := pool.QueryRow(ctx, query, user.Email, user.UserName, user.Name, user.HashedPassword, user.GoogleId, user.AvatarUrl).Scan(
		&user.ID,
		&user.Role,
		&user.Email,
		&user.UserName,
		&user.Name,
		&user.AvatarUrl,
		&user.PhoneNumber,
		&user.IsActive,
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
		SELECT id, role, email, user_name, name, hashed_password, google_id, avatar_url, phone_number, is_active, created_at, updated_at, deleted_at
		FROM users
		WHERE email = $1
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
		&user.IsActive,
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
		SELECT id, role, email, user_name, name, avatar_url, phone_number, is_active, created_at, updated_at, deleted_at
		FROM users
		WHERE user_name = $1
	`

	err := pool.QueryRow(ctx, query, userName).Scan(
		&user.ID,
		&user.Role,
		&user.Email,
		&user.UserName,
		&user.Name,
		&user.AvatarUrl,
		&user.PhoneNumber,
		&user.IsActive,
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
		SELECT id, role, email, user_name, name, avatar_url, phone_number, is_active, created_at, updated_at, deleted_at
		FROM users
		WHERE id = $1
	`

	err := pool.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Role,
		&user.Email,
		&user.UserName,
		&user.Name,
		&user.AvatarUrl,
		&user.PhoneNumber,
		&user.IsActive,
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

// CreateOAuthHandoff stores an OAuth result briefly, keyed by a hash of a
// random one-time code. The raw code is only sent to the frontend.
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

// ConsumeOAuthHandoff atomically returns a valid handoff once and deletes it.
// A deleted row cannot be exchanged a second time and does not leave token data
// stored after the frontend has received it.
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
