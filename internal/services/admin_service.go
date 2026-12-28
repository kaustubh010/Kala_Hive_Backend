package services

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/models"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/repository"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/response"
)

type AdminService struct {
	pool *pgxpool.Pool
}

func NewAdminService(pool *pgxpool.Pool) *AdminService {
	return &AdminService{pool: pool}
}

func (s *AdminService) ListUsers(ctx context.Context, role *string, isActive *bool, search *string, limit, offset int) ([]models.User, int64, error) {
	return repository.ListUsers(ctx, s.pool, role, isActive, search, limit, offset)
}

func (s *AdminService) GetUser(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	user, err := repository.GetUserByID(s.pool, userID.String())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("user not found")
		}
		return nil, err
	}
	return user, nil
}

func (s *AdminService) UpdateUserStatus(ctx context.Context, adminID, targetUserID uuid.UUID, isActive bool) (*models.User, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	user, err := repository.UpdateUserActiveStatus(ctx, tx, targetUserID, isActive)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("user not found")
		}
		return nil, err
	}

	action := "user_disabled"
	if isActive {
		action = "user_enabled"
	}
	if err := repository.LogAdminAction(ctx, tx, adminID, action, "user", targetUserID, map[string]any{
		"is_active": isActive,
	}); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *AdminService) ListVerificationRequests(ctx context.Context, status *string, limit, offset int) ([]models.ArtistVerificationRequest, int64, error) {
	return repository.ListVerificationRequests(ctx, s.pool, status, limit, offset)
}

func (s *AdminService) GetVerificationRequest(ctx context.Context, requestID uuid.UUID) (*models.ArtistVerificationRequest, error) {
	req, err := repository.GetVerificationRequestByID(ctx, s.pool, requestID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("verification request not found")
		}
		return nil, err
	}
	return req, nil
}

func (s *AdminService) ReviewVerificationRequest(ctx context.Context, adminID, requestID uuid.UUID, status models.VerificationStatus, adminNotes *string) (*models.ArtistVerificationRequest, error) {
	if status != models.VerificationApproved && status != models.VerificationRejected {
		return nil, response.BadRequest("status must be 'approved' or 'rejected'")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	req, err := repository.ReviewVerificationRequest(ctx, tx, requestID, adminID, status, adminNotes)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("pending verification request not found")
		}
		return nil, err
	}

	action := "artist_rejected"
	if status == models.VerificationApproved {
		action = "artist_approved"
	}
	if err := repository.LogAdminAction(ctx, tx, adminID, action, "artist", req.ArtistID, map[string]any{
		"request_id":  requestID,
		"admin_notes": adminNotes,
	}); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return req, nil
}

func (s *AdminService) ListArtworks(ctx context.Context, status *string, artistID *uuid.UUID, search *string, limit, offset int) ([]models.Artwork, int64, error) {
	return repository.ListAllArtworks(ctx, s.pool, status, artistID, search, limit, offset)
}

func (s *AdminService) UpdateArtworkStatus(ctx context.Context, adminID, artworkID uuid.UUID, status models.Status, reason *string) (*models.Artwork, error) {
	switch status {
	case models.StatusDraft, models.StatusPublished, models.StatusSold, models.StatusArchived:
	default:
		return nil, response.BadRequest("invalid artwork status")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	artwork, err := repository.AdminUpdateArtworkStatus(ctx, tx, artworkID, status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("artwork not found")
		}
		return nil, err
	}

	if err := repository.LogAdminAction(ctx, tx, adminID, "artwork_status_changed", "artwork", artworkID, map[string]any{
		"status": status,
		"reason": reason,
	}); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return artwork, nil
}

func (s *AdminService) ListAuditLogs(ctx context.Context, adminID *uuid.UUID, entityType *string, limit, offset int) ([]models.AdminAction, int64, error) {
	return repository.ListAdminActions(ctx, s.pool, adminID, entityType, limit, offset)
}
