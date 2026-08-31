package services

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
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
	maxAttempts := 3
	for i := 0; i < maxAttempts; i++ {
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

func (s *AuthService) issueTokens(subjectID uuid.UUID, role, ip, userAgent string) (auth.TokenPair, error) {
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
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, response.BadRequest("failed to generate a hashed password")
	}

	hashedPasswordStr := string(hashedPassword)
	username, err := s.giveUniqueUserName(email)
	if err != nil {
		return nil, response.BadRequest(err.Error())
	}

	user := &models.User{
		Name:           name,
		Email:          email,
		UserName:       username,
		HashedPassword: &hashedPasswordStr,
	}

	createdUser, err := repository.CreateUser(s.pool, user)
	if err != nil {
		return nil, response.BadRequest(err.Error())
	}

	tokens, err := s.issueTokens(createdUser.ID, string(createdUser.Role), ip, userAgent)
	if err != nil {
		return nil, response.BadRequest(err.Error())
	}

	return &AuthResult{
		User:   createdUser,
		Tokens: tokens,
	}, nil
}

func (s *AuthService) LoginUserWithPassword(ctx context.Context, email, password, ip, userAgent string) (*AuthResult, error) {
	user, err := repository.GetUserByEmail(s.pool, email)
	if err != nil {
		return nil, response.BadRequest(err.Error())
	}

	if user.HashedPassword == nil {
		return nil, response.BadRequest("the password is null")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(*user.HashedPassword),
		[]byte(password),
	)
	if err != nil {
		return nil, response.BadRequest("Invalid credentials")
	}

	tokens, err := s.issueTokens(user.ID, string(user.Role), ip, userAgent)
	if err != nil {
		return nil, response.BadRequest(err.Error())
	}

	return &AuthResult{
		User:   user,
		Tokens: tokens,
	}, nil
}

func (s *AuthService) RegisterWithGoogle(ctx context.Context, googleID, name, email, picture, ip, userAgent string) (*AuthResult, error) {
	existingUser, err := repository.GetUserByEmail(s.pool, email)
	if err == nil && existingUser != nil {
		if existingUser.GoogleId == nil {
			existingUser.GoogleId = &googleID
			if err := repository.UpdateUserGoogleId(s.pool, existingUser.ID, googleID); err != nil {
				return nil, response.BadRequest("failed to link Google account")
			}
		}

		tokens, err := s.issueTokens(existingUser.ID, string(existingUser.Role), ip, userAgent)
		if err != nil {
			return nil, response.BadRequest(err.Error())
		}

		return &AuthResult{
			User:   existingUser,
			Tokens: tokens,
		}, nil
	}

	username, err := s.giveUniqueUserName(email)
	if err != nil {
		return nil, response.BadRequest(err.Error())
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
		return nil, response.BadRequest(err.Error())
	}

	tokens, err := s.issueTokens(createdUser.ID, string(createdUser.Role), ip, userAgent)
	if err != nil {
		return nil, response.BadRequest(err.Error())
	}

	return &AuthResult{
		User:   createdUser,
		Tokens: tokens,
	}, nil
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
