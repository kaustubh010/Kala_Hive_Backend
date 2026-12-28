package services

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/auth"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/config"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/models"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/repository"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/response"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/utils"
	"golang.org/x/crypto/bcrypt"
)

type AuthResult struct {
	User   *models.User   `json:"user"`
	Tokens auth.TokenPair `json:"tokens"`
}

type MeResult struct {
	User          *models.User          `json:"user"`
	ArtistProfile *models.ArtistProfile `json:"artist_profile,omitempty"`
}

type AuthService struct {
	pool       *pgxpool.Pool
	cfg        *config.Config
	jwtManager *auth.JWTManager
}

func NewAuthService(pool *pgxpool.Pool, cfg *config.Config, jwtManager *auth.JWTManager) *AuthService {
	return &AuthService{
		pool:       pool,
		cfg:        cfg,
		jwtManager: jwtManager,
	}
}

func (s *AuthService) giveUniqueUserName(email string) (string, error) {
	username := utils.GenerateUserName(email)
	exists, err := repository.DoesUserNameExists(s.pool, username)
	if err != nil {
		return "", response.BadRequest("failed to validate username availability")
	}
	if !exists {
		return username, nil
	}
	for i := 0; i < 3; i++ {
		username = utils.GenerateUserName(email)
		exists, err := repository.DoesUserNameExists(s.pool, username)
		if err != nil {
			return "", response.BadRequest("failed to validate username availability")
		}
		if !exists {
			return username, nil
		}
	}
	return "", response.BadRequest("failed to generate a unique username")
}

func (s *AuthService) IssueTokens(subjectID uuid.UUID, role, ip, userAgent string) (auth.TokenPair, error) {
	tokens, refreshID, err := s.jwtManager.GeneratePair(subjectID.String(), role)
	if err != nil {
		return auth.TokenPair{}, err
	}
	hash := auth.HMACSHA256(s.cfg.JWTSecret, tokens.RefreshToken)
	if err := repository.CreateRefreshToken(s.pool, subjectID, refreshID, hash, ip, userAgent, tokens.RefreshTokenExpiresAt); err != nil {
		return auth.TokenPair{}, err
	}
	return tokens, nil
}

func (s *AuthService) RegisterUserWithPassword(ctx context.Context, name, email, password, ip, userAgent string) (*AuthResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, response.BadRequest("failed to generate a hashed password")
	}

	hashedPasswordStr := string(hashedPassword)
	username, err := s.giveUniqueUserName(email)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Name:           strings.TrimSpace(name),
		Email:          email,
		UserName:       username,
		HashedPassword: &hashedPasswordStr,
	}

	createdUser, err := repository.CreateUser(s.pool, user)
	if err != nil {
		if strings.Contains(err.Error(), "users_email_key") {
			return nil, response.Conflict("email is already registered")
		}
		return nil, err
	}

	tokens, err := s.IssueTokens(createdUser.ID, string(createdUser.Role), ip, userAgent)
	if err != nil {
		return nil, err
	}

	return &AuthResult{
		User:   createdUser,
		Tokens: tokens,
	}, nil
}

func (s *AuthService) LoginUserWithPassword(ctx context.Context, email, password, ip, userAgent string) (*AuthResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	user, err := repository.GetUserByEmail(s.pool, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.Unauthorized("invalid credentials")
		}
		return nil, err
	}

	if !user.IsActive {
		return nil, response.Forbidden("account is disabled")
	}

	if user.HashedPassword == nil {
		return nil, response.Unauthorized("this account uses Google sign-in; please continue with Google")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(*user.HashedPassword), []byte(password)); err != nil {
		return nil, response.Unauthorized("invalid credentials")
	}

	tokens, err := s.IssueTokens(user.ID, string(user.Role), ip, userAgent)
	if err != nil {
		return nil, err
	}

	return &AuthResult{
		User:   user,
		Tokens: tokens,
	}, nil
}

func (s *AuthService) RegisterWithGoogle(ctx context.Context, googleID, name, email, picture, ip, userAgent string) (*AuthResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	existingUser, err := repository.GetUserByEmail(s.pool, email)
	if err == nil && existingUser != nil {
		if !existingUser.IsActive {
			return nil, response.Forbidden("account is disabled")
		}
		if existingUser.GoogleId == nil {
			existingUser.GoogleId = &googleID
			if err := repository.UpdateUserGoogleId(s.pool, existingUser.ID, googleID); err != nil {
				return nil, response.BadRequest("failed to link Google account")
			}
		}

		tokens, err := s.IssueTokens(existingUser.ID, string(existingUser.Role), ip, userAgent)
		if err != nil {
			return nil, err
		}

		return &AuthResult{
			User:   existingUser,
			Tokens: tokens,
		}, nil
	}

	username, err := s.giveUniqueUserName(email)
	if err != nil {
		return nil, err
	}

	newUser := &models.User{
		Name:      name,
		Email:     email,
		UserName:  username,
		GoogleId:  &googleID,
		AvatarUrl: &picture,
	}

	createdUser, err := repository.CreateUser(s.pool, newUser)
	if err != nil {
		return nil, err
	}

	tokens, err := s.IssueTokens(createdUser.ID, string(createdUser.Role), ip, userAgent)
	if err != nil {
		return nil, err
	}

	return &AuthResult{
		User:   createdUser,
		Tokens: tokens,
	}, nil
}

func (s *AuthService) RefreshTokens(ctx context.Context, refreshToken, ip, userAgent string) (*AuthResult, error) {
	claims, err := s.jwtManager.Parse(refreshToken)
	if err != nil {
		return nil, response.Unauthorized("invalid or expired refresh token")
	}

	tokenHash := auth.HMACSHA256(s.cfg.JWTSecret, refreshToken)
	rec, err := repository.GetRefreshTokenByHash(ctx, s.pool, tokenHash)
	if err != nil {
		return nil, response.Unauthorized("refresh token not recognized")
	}
	if rec.RevokedAt != nil {
		return nil, response.Unauthorized("refresh token has been revoked")
	}
	if time.Now().After(rec.ExpiresAt) {
		return nil, response.Unauthorized("refresh token has expired")
	}

	user, err := repository.GetUserByID(s.pool, claims.Subject)
	if err != nil {
		return nil, response.Unauthorized("user not found")
	}
	if !user.IsActive {
		return nil, response.Forbidden("account is disabled")
	}

	// Rotate: revoke old refresh token and issue a fresh pair.
	if _, err := repository.RevokeRefreshTokenByHash(ctx, s.pool, tokenHash); err != nil {
		return nil, err
	}

	tokens, err := s.IssueTokens(user.ID, string(user.Role), ip, userAgent)
	if err != nil {
		return nil, err
	}

	return &AuthResult{
		User:   user,
		Tokens: tokens,
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	if strings.TrimSpace(refreshToken) == "" {
		return response.BadRequest("refresh_token is required")
	}
	tokenHash := auth.HMACSHA256(s.cfg.JWTSecret, refreshToken)
	revoked, err := repository.RevokeRefreshTokenByHash(ctx, s.pool, tokenHash)
	if err != nil {
		return err
	}
	if !revoked {
		return response.BadRequest("refresh token is invalid or already revoked")
	}
	return nil
}

func (s *AuthService) LogoutAll(ctx context.Context, userID uuid.UUID) (int64, error) {
	return repository.RevokeAllUserRefreshTokens(ctx, s.pool, userID)
}

func (s *AuthService) GetMe(ctx context.Context, userID uuid.UUID) (*MeResult, error) {
	user, err := repository.GetUserByID(s.pool, userID.String())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("user not found")
		}
		return nil, err
	}
	res := &MeResult{User: user}
	if profile, err := repository.GetArtistProfileByUserID(ctx, s.pool, userID); err == nil {
		res.ArtistProfile = profile
	}
	return res, nil
}

func (s *AuthService) UpdateMe(ctx context.Context, userID uuid.UUID, name, avatarURL, phoneNumber, location *string) (*models.User, error) {
	if name != nil {
		trimmed := strings.TrimSpace(*name)
		if trimmed == "" {
			return nil, response.BadRequest("name cannot be empty")
		}
		name = &trimmed
	}
	user, err := repository.UpdateUserProfile(ctx, s.pool, userID, name, avatarURL, phoneNumber, location)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("user not found")
		}
		return nil, err
	}
	return user, nil
}

func (s *AuthService) ChangePassword(ctx context.Context, userID uuid.UUID, currentPassword, newPassword string) error {
	if len(newPassword) < 6 {
		return response.BadRequest("new password must be at least 6 characters")
	}
	user, err := repository.GetUserByID(s.pool, userID.String())
	if err != nil {
		return response.NotFound("user not found")
	}
	if user.HashedPassword != nil {
		if currentPassword == "" {
			return response.BadRequest("current_password is required")
		}
		if err := bcrypt.CompareHashAndPassword([]byte(*user.HashedPassword), []byte(currentPassword)); err != nil {
			return response.Unauthorized("current password is incorrect")
		}
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return repository.UpdateUserPassword(ctx, s.pool, userID, string(hashed))
}

func (s *AuthService) VerifyEmail(ctx context.Context, token string) (*models.User, error) {
	if strings.TrimSpace(token) == "" {
		return nil, response.BadRequest("verification token is required")
	}
	claims, err := s.jwtManager.Parse(token)
	if err != nil || claims.Purpose != "email_verify" {
		return nil, response.BadRequest("invalid or expired verification token")
	}
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return nil, response.BadRequest("invalid token subject")
	}
	user, err := repository.MarkEmailVerified(ctx, s.pool, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("user not found")
		}
		return nil, err
	}
	return user, nil
}

func (s *AuthService) CreateOAuthHandoff(ctx context.Context, res *AuthResult, handoffCode string) error {
	codeHash := auth.HMACSHA256(s.cfg.JWTSecret, handoffCode)
	return repository.CreateOAuthHandoff(s.pool, codeHash, res, time.Now().Add(s.cfg.OAuthHandoffTTL))
}

func (s *AuthService) ConsumeOAuthHandoff(ctx context.Context, code string) (*AuthResult, error) {
	codeHash := auth.HMACSHA256(s.cfg.JWTSecret, code)
	payload, err := repository.ConsumeOAuthHandoff(s.pool, codeHash)
	if err != nil {
		return nil, response.BadRequest("invalid, expired, or already-used OAuth code")
	}
	var result AuthResult
	if err := json.Unmarshal(payload, &result); err != nil {
		return nil, response.BadRequest("failed to read OAuth result")
	}
	return &result, nil
}
