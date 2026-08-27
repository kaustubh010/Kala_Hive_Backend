package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/auth"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/config"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/repository"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/response"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/services"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/utils"
	"golang.org/x/oauth2"
)

type PasswordRegisterRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type PasswordLoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type GoogleRegisterRequest struct {
	Email    string `json:"email" binding:"required"`
	GoogleId string `json:"google_id" binding:"required"`
}

type GoogleUserInfo struct {
	ID      string `json:"id"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Picture string `json:"picture"`
}

type OAuthCodeExchangeRequest struct {
	Code string `json:"code" binding:"required"`
}

func RegisterWithPasswordHandler(pool *pgxpool.Pool, jwtManager *auth.JWTManager, cfg *config.Config) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var registerRequest PasswordRegisterRequest

		if err := ctx.BindJSON(&registerRequest); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}

		if len(registerRequest.Password) < 6 {
			response.Error(ctx, response.BadRequest("Password must be at least longer than 6 characters"))
			return
		}
		ip := ctx.ClientIP()
		userAgent := ctx.GetHeader("User-Agent")
		res, err := services.RegisterUserWithPassword(pool, *cfg, registerRequest.Name, registerRequest.Email, registerRequest.Password, jwtManager, ip, userAgent)

		if err != nil {
			if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
				response.Error(ctx, response.BadRequest("Email already resgistered"))
				return
			}
			response.Error(ctx, err)
			return
		}

		response.JSON(ctx, http.StatusCreated, "Account Created Successfully", res)
	}
}

func LoginWithPasswordHandler(pool *pgxpool.Pool, jwtManager *auth.JWTManager, cfg *config.Config) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var loginRequest PasswordLoginRequest

		if err := ctx.BindJSON(&loginRequest); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}

		if len(loginRequest.Password) < 6 {
			response.Error(ctx, response.BadRequest("Password must be at least longer than 6 characters"))
			return
		}

		ip := ctx.ClientIP()
		userAgent := ctx.GetHeader("User-Agent")
		res, err := services.LoginUserWithPassword(pool, *cfg, loginRequest.Email, loginRequest.Password, jwtManager, ip, userAgent)

		if err != nil {
			response.Error(ctx, err)
			return
		}

		response.JSON(ctx, http.StatusOK, "Logged In Successfully", res)
	}
}

func GoogleLoginHandler(oauthConfig *oauth2.Config, cfg *config.Config) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// 1. Generate state and code verifier (similar to arctic)
		state, err := utils.GenerateRandomString(32)
		if err != nil {
			response.Error(ctx, response.BadRequest("failed to generate state"))
			return
		}

		codeVerifier, err := utils.GenerateRandomString(43) // Standard length for PKCE verifier
		if err != nil {
			response.Error(ctx, response.BadRequest("failed to generate code verifier"))
			return
		}

		// 2. Build the Google authorization URL using PKCE choices
		// S256 challenge option generates the S256 hashed variant from the raw verifier automatically
		url := oauthConfig.AuthCodeURL(
			state,
			oauth2.AccessTypeOffline,
			oauth2.S256ChallengeOption(codeVerifier),
		)

		isProd := cfg.AppEnv == "production"

		// 3. Set the 'google_oauth_state' cookie
		ctx.SetCookie(
			"google_oauth_state", // Cookie name
			state,                // Value
			600,                  // MaxAge in seconds (10 minutes)
			"/",                  // Path
			"",                   // Domain (empty defaults to current host)
			isProd,               // Secure flag (true only in production)
			true,                 // HttpOnly flag
		)

		// 4. Set the 'google_code_verifier' cookie
		ctx.SetCookie(
			"google_code_verifier",
			codeVerifier,
			600,
			"/",
			"",
			isProd,
			true,
		)

		// 5. Respond with a 302 redirect to Google login consent page.
		ctx.Redirect(http.StatusFound, url)
	}
}

func GoogleCallbackHandler(pool *pgxpool.Pool, oauthConfig *oauth2.Config, cfg *config.Config, jwtManager *auth.JWTManager) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// 1. Fetch values from query parameters sent back by Google
		code := ctx.Query("code")
		state := ctx.Query("state")

		if code == "" || state == "" {
			response.Error(ctx, response.BadRequest("missing authorization code or state"))
			return
		}

		// 2. Read stored verification tokens from the client's secure cookies
		storedState, err := ctx.Cookie("google_oauth_state")
		if err != nil {
			response.Error(ctx, response.BadRequest("missing state cookie or session expired"))
			return
		}

		codeVerifier, err := ctx.Cookie("google_code_verifier")
		if err != nil {
			response.Error(ctx, response.BadRequest("missing code verifier cookie or session expired"))
			return
		}

		// 3. Clear the validation cookies immediately (Security Best Practice)
		isProd := cfg.AppEnv == "production"
		ctx.SetCookie("google_oauth_state", "", -1, "/", "", isProd, true)
		ctx.SetCookie("google_code_verifier", "", -1, "/", "", isProd, true)

		// 4. Validate State against CSRF attacks
		if state != storedState {
			response.Error(ctx, response.BadRequest("invalid state parameter (CSRF protection failed)"))
			return
		}

		// 5. Exchange the authorization code for an OAuth Access Token using PKCE
		token, err := oauthConfig.Exchange(
			context.Background(),
			code,
			oauth2.VerifierOption(codeVerifier), // Passes the original unhashed code verifier
		)
		if err != nil {
			response.Error(ctx, response.BadRequest("failed to exchange code for token: "+err.Error()))
			return
		}

		// 6. Use the access token to fetch the user's profile info from Google
		client := oauthConfig.Client(context.Background(), token)
		resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
		if err != nil {
			response.Error(ctx, response.BadRequest("failed to fetch user info from google"))
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			response.Error(ctx, response.BadRequest("Google rejected the user info request"))
			return
		}

		var googleUser GoogleUserInfo
		if err := json.NewDecoder(resp.Body).Decode(&googleUser); err != nil {
			response.Error(ctx, response.BadRequest("failed to parse google profile info"))
			return
		}
		if googleUser.ID == "" || googleUser.Email == "" {
			response.Error(ctx, response.BadRequest("Google did not return a verified user identity"))
			return
		}

		ip := ctx.ClientIP()
		userAgent := ctx.GetHeader("User-Agent")
		res, err := services.RegisterWithGoogle(pool, *cfg, googleUser.ID, googleUser.Name, googleUser.Email, googleUser.Picture, jwtManager, ip, userAgent)

		if err != nil {
			response.Error(ctx, err)
			return
		}

		if cfg.FrontendOAuthCallbackURL == "" {
			response.Error(ctx, response.BadRequest("FRONTEND_OAUTH_CALLBACK_URL is not configured"))
			return
		}
		frontendURL, err := url.Parse(cfg.FrontendOAuthCallbackURL)
		if err != nil || frontendURL.Scheme == "" || frontendURL.Host == "" {
			response.Error(ctx, response.BadRequest("FRONTEND_OAUTH_CALLBACK_URL must be an absolute URL"))
			return
		}

		handoffCode, err := utils.GenerateRandomString(32)
		if err != nil {
			response.Error(ctx, response.BadRequest("failed to create OAuth handoff"))
			return
		}
		codeHash := auth.HMACSHA256(cfg.JWTSecret, handoffCode)
		if err := repository.CreateOAuthHandoff(pool, codeHash, res, time.Now().Add(cfg.OAuthHandoffTTL)); err != nil {
			response.Error(ctx, response.BadRequest("failed to create OAuth handoff"))
			return
		}

		query := frontendURL.Query()
		query.Set("oauth_code", handoffCode)
		frontendURL.RawQuery = query.Encode()
		ctx.Redirect(http.StatusFound, frontendURL.String())
	}
}

// GoogleOAuthExchangeHandler exchanges a one-time callback code for the normal
// auth response. The frontend must call it immediately after its redirect.
func GoogleOAuthExchangeHandler(pool *pgxpool.Pool, cfg *config.Config) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var request OAuthCodeExchangeRequest
		if err := ctx.ShouldBindJSON(&request); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		payload, err := repository.ConsumeOAuthHandoff(pool, auth.HMACSHA256(cfg.JWTSecret, request.Code))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid, expired, or already-used OAuth code"))
			return
		}
		var result services.AuthResult
		if err := json.Unmarshal(payload, &result); err != nil {
			response.Error(ctx, response.BadRequest("failed to read OAuth result"))
			return
		}
		response.JSON(ctx, http.StatusOK, "Google login successful", &result)
	}
}
