package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type Config struct {
	DatabaseURL              string
	Port                     string
	JWTSecret                string
	JWTIssuer                string
	AccessTokenTTL           time.Duration
	RefreshTokenTTL          time.Duration
	AppEnv                   string
	ClientID                 string
	ClientSecret             string
	RedirectURL              string
	FrontendOAuthCallbackURL string
	FrontendOrigin           string
	OAuthHandoffTTL          time.Duration
	LocalUploadDir           string
	PublicBaseURL            string
	MaxUploadBytes           int64
	UploadDriver             string
}

func Load() (*Config, error) {
	var err error = godotenv.Load()

	if err != nil {
		log.Println("Warning! .env file not found")
	}

	var config *Config = &Config{
		DatabaseURL:              getEnv("DATABASE_URL", ""),
		Port:                     getEnv("PORT", ""),
		JWTSecret:                getEnv("JWT_SECRET", ""),
		JWTIssuer:                getEnv("JWT_ISSUER", ""),
		AccessTokenTTL:           getDuration("ACCESS_TOKEN_TTL", 15*time.Minute),
		RefreshTokenTTL:          getDuration("REFRESH_TOKEN_TTL", 30*24*time.Hour),
		AppEnv:                   getEnv("APP_ENV", ""),
		ClientID:                 getEnv("CLIENT_ID", ""),
		ClientSecret:             getEnv("CLIENT_SECRET", ""),
		RedirectURL:              getEnv("REDIRECT_URL", ""),
		FrontendOAuthCallbackURL: getEnv("FRONTEND_OAUTH_CALLBACK_URL", ""),
		FrontendOrigin:           getEnv("FRONTEND_ORIGIN", ""),
		OAuthHandoffTTL:          getDuration("OAUTH_HANDOFF_TTL", 5*time.Minute),
		MaxUploadBytes:           int64(getInt("MAX_UPLOAD_MB", 10)) * 1024 * 1024,
		LocalUploadDir:           getEnv("LOCAL_UPLOAD_DIR", "./uploads"),
		PublicBaseURL:            getEnv("PUBLIC_BASE_URL", "http://localhost:8080"),
		UploadDriver:             getEnv("UPLOAD_DRIVER", "local"),
	}

	return config, nil
}

func GetGoogleOAuthConfig(clientID, clientSecret, redirectURL string) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Endpoint:     google.Endpoint,
		Scopes: []string{
			"openid",
			"email",
			"profile",
		},
	}
}

func getEnv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		// Environment variables should normally be unquoted. Accept a quoted
		// value as well so it cannot become part of an OAuth client ID or URL.
		if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
			return value[1 : len(value)-1]
		}
		return value
	}
	return fallback
}

func getDuration(key string, fallback time.Duration) time.Duration {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	if strings.HasSuffix(strings.ToLower(raw), "d") {
		days, err := strconv.Atoi(strings.TrimSuffix(strings.ToLower(raw), "d"))
		if err == nil {
			return time.Duration(days) * 24 * time.Hour
		}
	}
	value, err := time.ParseDuration(raw)
	if err != nil {
		return fallback
	}
	return value
}

func getInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}