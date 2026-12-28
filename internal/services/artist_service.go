package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kaustubh010/Kala_Hive_Backend/internal/auth"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/models"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/repository"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/response"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/utils"
)

type ArtworkDetailResponse struct {
	models.Artwork
	Tags   []models.Tag          `json:"tags"`
	Images []models.ArtworkImage `json:"images"`
}

// Kept as alias for clarity with existing references.
type CreateArtworkResponse = ArtworkDetailResponse

type ArtistApplyInput struct {
	Bio               *string
	CoverImageURL     *string
	InstagramHandle   *string
	YoutubeHandle     *string
	WebsiteURL        *string
	PortfolioTags     []string
	SampleArtworkURLs []string
}

type ArtistApplyResult struct {
	User                *models.User                      `json:"user"`
	ArtistProfile       *models.ArtistProfile             `json:"artist_profile"`
	VerificationRequest *models.ArtistVerificationRequest `json:"verification_request,omitempty"`
	Tokens              auth.TokenPair                    `json:"tokens"`
}

type ArtistService struct {
	pool        *pgxpool.Pool
	authService *AuthService
}

func NewArtistService(pool *pgxpool.Pool, authService *AuthService) *ArtistService {
	return &ArtistService{
		pool:        pool,
		authService: authService,
	}
}

func (s *ArtistService) ApplyAsArtist(ctx context.Context, userID uuid.UUID, input ArtistApplyInput, ip, userAgent string) (*ArtistApplyResult, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	initialStatus := models.VerificationUnverified
	if len(input.SampleArtworkURLs) > 0 {
		initialStatus = models.VerificationPending
	}

	user, err := repository.UpdateUserRole(ctx, tx, userID, models.RoleArtist)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("user not found")
		}
		return nil, err
	}

	profile, err := repository.CreateArtistProfile(
		ctx,
		tx,
		userID,
		initialStatus,
		input.Bio,
		input.CoverImageURL,
		input.InstagramHandle,
		input.YoutubeHandle,
		input.WebsiteURL,
		input.PortfolioTags,
	)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			return nil, response.Conflict("artist profile already exists for this user")
		}
		return nil, err
	}

	var verReq *models.ArtistVerificationRequest
	if len(input.SampleArtworkURLs) > 0 {
		verReq, err = repository.CreateVerificationRequest(ctx, tx, userID, input.SampleArtworkURLs)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	tokens, err := s.authService.IssueTokens(user.ID, string(user.Role), ip, userAgent)
	if err != nil {
		return nil, err
	}

	return &ArtistApplyResult{
		User:                user,
		ArtistProfile:       profile,
		VerificationRequest: verReq,
		Tokens:              tokens,
	}, nil
}

func (s *ArtistService) GetProfile(ctx context.Context, userID uuid.UUID) (*models.ArtistProfile, error) {
	profile, err := repository.GetArtistProfileByUserID(ctx, s.pool, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("artist profile not found")
		}
		return nil, err
	}
	return profile, nil
}

func (s *ArtistService) UpdateProfile(ctx context.Context, userID uuid.UUID, bio, coverURL, ig, yt, website *string, portfolioTags []string) (*models.ArtistProfile, error) {
	profile, err := repository.UpdateArtistProfile(ctx, s.pool, userID, bio, coverURL, ig, yt, website, portfolioTags)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("artist profile not found")
		}
		return nil, err
	}
	return profile, nil
}

func (s *ArtistService) SubmitVerificationRequest(ctx context.Context, artistID uuid.UUID, sampleArtworkURLs []string) (*models.ArtistVerificationRequest, error) {
	if len(sampleArtworkURLs) == 0 {
		return nil, response.BadRequest("at least one sample artwork URL is required")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	hasPending, err := repository.HasPendingVerificationRequest(ctx, tx, artistID)
	if err != nil {
		return nil, err
	}
	if hasPending {
		return nil, response.Conflict("you already have a pending verification request")
	}

	req, err := repository.CreateVerificationRequest(ctx, tx, artistID, sampleArtworkURLs)
	if err != nil {
		return nil, err
	}

	if err := repository.SetArtistProfileVerificationStatus(ctx, tx, artistID, models.VerificationPending); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return req, nil
}

func (s *ArtistService) ListVerificationRequests(ctx context.Context, artistID uuid.UUID) ([]models.ArtistVerificationRequest, error) {
	return repository.ListArtistVerificationRequests(ctx, s.pool, artistID)
}

func (s *ArtistService) GetVerificationRequest(ctx context.Context, artistID, requestID uuid.UUID) (*models.ArtistVerificationRequest, error) {
	req, err := repository.GetArtistVerificationRequestByID(ctx, s.pool, artistID, requestID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("verification request not found")
		}
		return nil, err
	}
	return req, nil
}

func (s *ArtistService) GetDashboard(ctx context.Context, artistID uuid.UUID) (*models.ArtistDashboard, error) {
	dash, err := repository.GetArtistDashboard(ctx, s.pool, artistID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("artist not found")
		}
		return nil, err
	}
	return dash, nil
}

func dedupeUUIDs(ids []uuid.UUID) []uuid.UUID {
	if ids == nil {
		return nil
	}
	seen := make(map[uuid.UUID]struct{}, len(ids))
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func (s *ArtistService) CreateArtwork(
	artistID uuid.UUID,
	title string,
	description *string,
	price *int64,
	currency string,
	medium *string,
	style *string,
	requestedStatus models.Status,
	imageIDs []uuid.UUID,
	tagIDs []uuid.UUID,
) (*ArtworkDetailResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	imageIDs = dedupeUUIDs(imageIDs)
	tagIDs = dedupeUUIDs(tagIDs)

	title = strings.TrimSpace(title)
	if title == "" {
		return nil, response.BadRequest("title is required")
	}
	if price != nil && *price < 0 {
		return nil, response.BadRequest("price cannot be negative")
	}
	if len(imageIDs) == 0 {
		return nil, response.BadRequest("at least one image is required")
	}

	currency = strings.ToUpper(strings.TrimSpace(currency))
	if currency == "" {
		currency = "INR"
	}

	status := requestedStatus
	if status == "" {
		status = models.StatusDraft
	}
	if status != models.StatusDraft && status != models.StatusPublished {
		return nil, response.BadRequest("initial status must be DRAFT or PUBLISHED")
	}
	if status == models.StatusPublished {
		verStatus, err := repository.GetArtistVerificationStatus(ctx, s.pool, artistID)
		if err != nil {
			return nil, err
		}
		if verStatus != models.VerificationApproved {
			return nil, response.Forbidden("only verified artists can publish artworks")
		}
	}

	slug := utils.GenerateUniqueSlug(title)

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if err := repository.ValidateUploadedFiles(ctx, tx, artistID, imageIDs); err != nil {
		return nil, err
	}
	if err := repository.ValidateTagsExist(ctx, tx, tagIDs); err != nil {
		return nil, err
	}

	artwork, err := repository.CreateArtwork(ctx, tx, artistID, title, slug, description, price, currency, medium, style, status)
	if err != nil {
		return nil, err
	}

	if err := repository.CreateArtworkTags(ctx, tx, artwork.ID, tagIDs); err != nil {
		return nil, err
	}
	if err := repository.CreateArtworkImages(ctx, tx, artwork.ID, imageIDs); err != nil {
		return nil, err
	}

	tags, err := repository.FetchArtworkTags(ctx, tx, artwork.ID)
	if err != nil {
		return nil, err
	}
	images, err := repository.FetchArtworkImages(ctx, tx, artwork.ID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &ArtworkDetailResponse{
		Artwork: *artwork,
		Tags:    tags,
		Images:  images,
	}, nil
}

func (s *ArtistService) ListArtworks(ctx context.Context, artistID uuid.UUID, status *string, limit, offset int) ([]ArtworkDetailResponse, int64, error) {
	artworks, total, err := repository.FetchArtistArtworks(ctx, s.pool, artistID, status, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	results := make([]ArtworkDetailResponse, 0, len(artworks))
	for _, a := range artworks {
		tags, err := repository.FetchArtworkTags(ctx, s.pool, a.ID)
		if err != nil {
			return nil, 0, err
		}
		images, err := repository.FetchArtworkImages(ctx, s.pool, a.ID)
		if err != nil {
			return nil, 0, err
		}
		results = append(results, ArtworkDetailResponse{
			Artwork: a,
			Tags:    tags,
			Images:  images,
		})
	}
	return results, total, nil
}

func (s *ArtistService) GetArtwork(ctx context.Context, artistID, artworkID uuid.UUID) (*ArtworkDetailResponse, error) {
	artwork, err := repository.FetchArtistArtworkByID(ctx, s.pool, artistID, artworkID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("artwork not found")
		}
		return nil, err
	}
	tags, err := repository.FetchArtworkTags(ctx, s.pool, artwork.ID)
	if err != nil {
		return nil, err
	}
	images, err := repository.FetchArtworkImages(ctx, s.pool, artwork.ID)
	if err != nil {
		return nil, err
	}
	return &ArtworkDetailResponse{
		Artwork: *artwork,
		Tags:    tags,
		Images:  images,
	}, nil
}

func (s *ArtistService) UpdateArtwork(
	ctx context.Context,
	artistID uuid.UUID,
	artworkID uuid.UUID,
	title *string,
	description *string,
	price *int64,
	currency *string,
	medium *string,
	style *string,
	tagIDs []uuid.UUID,
	imageIDs []uuid.UUID,
) (*ArtworkDetailResponse, error) {
	if title != nil {
		trimmed := strings.TrimSpace(*title)
		if trimmed == "" {
			return nil, response.BadRequest("title cannot be empty")
		}
		title = &trimmed
	}
	if price != nil && *price < 0 {
		return nil, response.BadRequest("price cannot be negative")
	}
	if currency != nil {
		upper := strings.ToUpper(strings.TrimSpace(*currency))
		currency = &upper
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	artwork, err := repository.UpdateArtwork(ctx, tx, artistID, artworkID, title, description, price, currency, medium, style)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("artwork not found")
		}
		return nil, err
	}

	if tagIDs != nil {
		tagIDs = dedupeUUIDs(tagIDs)
		if err := repository.ValidateTagsExist(ctx, tx, tagIDs); err != nil {
			return nil, err
		}
		if err := repository.DeleteArtworkTags(ctx, tx, artworkID); err != nil {
			return nil, err
		}
		if err := repository.CreateArtworkTags(ctx, tx, artworkID, tagIDs); err != nil {
			return nil, err
		}
	}

	if imageIDs != nil {
		imageIDs = dedupeUUIDs(imageIDs)
		if len(imageIDs) == 0 {
			return nil, response.BadRequest("at least one image is required")
		}
		if err := repository.ValidateUploadedFiles(ctx, tx, artistID, imageIDs); err != nil {
			return nil, err
		}
		if err := repository.DeleteArtworkImages(ctx, tx, artworkID); err != nil {
			return nil, err
		}
		if err := repository.CreateArtworkImages(ctx, tx, artworkID, imageIDs); err != nil {
			return nil, err
		}
	}

	tags, err := repository.FetchArtworkTags(ctx, tx, artworkID)
	if err != nil {
		return nil, err
	}
	images, err := repository.FetchArtworkImages(ctx, tx, artworkID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &ArtworkDetailResponse{
		Artwork: *artwork,
		Tags:    tags,
		Images:  images,
	}, nil
}

func (s *ArtistService) UpdateArtworkStatus(ctx context.Context, artistID, artworkID uuid.UUID, status models.Status) (*models.Artwork, error) {
	switch status {
	case models.StatusDraft, models.StatusPublished, models.StatusSold, models.StatusArchived:
	default:
		return nil, response.BadRequest(fmt.Sprintf("invalid status: %s", status))
	}

	if status == models.StatusPublished {
		verStatus, err := repository.GetArtistVerificationStatus(ctx, s.pool, artistID)
		if err != nil {
			return nil, err
		}
		if verStatus != models.VerificationApproved {
			return nil, response.Forbidden("only verified artists can publish artworks")
		}
	}

	artwork, err := repository.UpdateArtworkStatus(ctx, s.pool, artistID, artworkID, status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("artwork not found")
		}
		return nil, err
	}
	return artwork, nil
}

func (s *ArtistService) DeleteArtwork(ctx context.Context, artistID, artworkID uuid.UUID) error {
	deleted, err := repository.SoftDeleteArtwork(ctx, s.pool, artistID, artworkID)
	if err != nil {
		return err
	}
	if !deleted {
		return response.NotFound("artwork not found")
	}
	return nil
}
