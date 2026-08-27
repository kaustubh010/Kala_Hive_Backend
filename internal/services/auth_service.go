package services

import (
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

func giveUniqueUserName(pool *pgxpool.Pool, email string) (string, error) {
	username := utils.GenerateUserName(email)
	exists, err := repository.DoesUserNameExists(pool, username)
	if err != nil {
		return "", response.BadRequest("failed to validate username availability")
	}
	if !exists {
		return username, nil
	}
	maxAttempts := 3
	for i := 0; i < maxAttempts; i++ {
		username = utils.GenerateUserName(email)
		exists, err := repository.DoesUserNameExists(pool, username)
		if err != nil {
			return "", response.BadRequest("failed to validate username availability")
		}
		if !exists {
			return username, nil
		}
		if i == maxAttempts-1 {
			username = utils.GenerateUserName(email)
		}
	}
	return "", response.BadRequest("failed to generate a unique username")
}

func issueTokens(pool *pgxpool.Pool, cfg config.Config, jwt *auth.JWTManager, subjectID uuid.UUID, role, ip, userAgent string) (auth.TokenPair, error) {
	tokens, refreshID, err := jwt.GeneratePair(subjectID.String(), role)
	if err != nil {
		return auth.TokenPair{}, err
	}
	hash := auth.HMACSHA256(cfg.JWTSecret, tokens.RefreshToken)
	if err := repository.CreateRefreshToken(pool, subjectID, refreshID, hash, ip, userAgent, tokens.RefreshTokenExpiresAt); err != nil {
		return auth.TokenPair{}, err
	}
	return tokens, nil
}

func RegisterUserWithPassword(pool *pgxpool.Pool, cfg config.Config, name string, email string, password string, jwtManager *auth.JWTManager, ip, userAgent string) (*AuthResult, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, response.BadRequest("failed to generate a hashed password")
	}

	hashedPasswordStr := string(hashedPassword)
	username, err := giveUniqueUserName(pool, email)
	if err != nil {
		return nil, response.BadRequest(err.Error())
	}

	user := &models.User{
		Name:           name,
		Email:          email,
		UserName:       username,
		HashedPassword: &hashedPasswordStr,
	}

	createdUser, err := repository.CreateUser(pool, user)

	if err != nil {
		return nil, response.BadRequest(err.Error())
	}

	tokens, err := issueTokens(pool, cfg, jwtManager, createdUser.ID, string(createdUser.Role), ip, userAgent)
	if err != nil {
		return nil, response.BadRequest(err.Error())
	}

	return &AuthResult{
		User:   createdUser,
		Tokens: tokens,
	}, nil
}

func LoginUserWithPassword(pool *pgxpool.Pool, cfg config.Config, email string, password string, jwtManager *auth.JWTManager, ip, userAgent string) (*AuthResult, error) {

	user, err := repository.GetUserByEmail(pool, email)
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

	tokens, err := issueTokens(pool, cfg, jwtManager, user.ID, string(user.Role), ip, userAgent)
	if err != nil {
		return nil, response.BadRequest(err.Error())
	}

	return &AuthResult{
		User:   user,
		Tokens: tokens,
	}, nil
}

func RegisterWithGoogle(pool *pgxpool.Pool, cfg config.Config, googleId, name string, email string, picture string, jwtManager *auth.JWTManager, ip, userAgent string) (*AuthResult, error) {

	existingUser, err := repository.GetUserByEmail(pool, email)
	if err == nil && existingUser != nil {
		// User exists! Link Google ID if it isn't linked yet, then log them in
		if existingUser.GoogleId == nil {
			existingUser.GoogleId = &googleId
			if err := repository.UpdateUserGoogleId(pool, existingUser.ID, googleId); err != nil {
				return nil, response.BadRequest("failed to link Google account")
			}
		}

		tokens, err := issueTokens(pool, cfg, jwtManager, existingUser.ID, string(existingUser.Role), ip, userAgent)
		if err != nil {
			return nil, response.BadRequest(err.Error())
		}

		return &AuthResult{
			User:   existingUser,
			Tokens: tokens,
		}, nil
	}

	// 8. If User does not exist, auto-register them using your safe username loop
	username, err := giveUniqueUserName(pool, email)
	if err != nil {
		return nil, response.BadRequest(err.Error())
	}

	newUser := &models.User{
		Name:      name,
		Email:     email,
		UserName:  username,
		GoogleId:  &googleId,
		AvatarUrl: &picture,
	}

	createdUser, err := repository.CreateUser(pool, newUser)

	if err != nil {
		return nil, response.BadRequest(err.Error())
	}

	tokens, err := issueTokens(pool, cfg, jwtManager, createdUser.ID, string(createdUser.Role), ip, userAgent)
	if err != nil {
		return nil, response.BadRequest(err.Error())
	}

	return &AuthResult{
		User:   createdUser,
		Tokens: tokens,
	}, nil
}
