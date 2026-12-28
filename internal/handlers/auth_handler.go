package handlers

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/config"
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

type AuthHandler struct {
	authService *services.AuthService
	oauthConfig *oauth2.Config
	cfg         *config.Config
}

func NewAuthHandler(authService *services.AuthService, oauthConfig *oauth2.Config, cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		oauthConfig: oauthConfig,
		cfg:         cfg,
	}
}

func (h *AuthHandler) RegisterWithPassword() gin.HandlerFunc {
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
		res, err := h.authService.RegisterUserWithPassword(ctx.Request.Context(), registerRequest.Name, registerRequest.Email, registerRequest.Password, ip, userAgent)

		if err != nil {
			if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
				response.Error(ctx, response.BadRequest("Email already registered"))
				return
			}
			response.Error(ctx, err)
			return
		}

		response.JSON(ctx, http.StatusCreated, "Account Created Successfully", res)
	}
}

func (h *AuthHandler) LoginWithPassword() gin.HandlerFunc {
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
		res, err := h.authService.LoginUserWithPassword(ctx.Request.Context(), loginRequest.Email, loginRequest.Password, ip, userAgent)

		if err != nil {
			response.Error(ctx, err)
			return
		}

		response.JSON(ctx, http.StatusOK, "Logged In Successfully", res)
	}
}

func (h *AuthHandler) GoogleLogin() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		state, err := utils.GenerateRandomString(32)
		if err != nil {
			response.Error(ctx, response.BadRequest("failed to generate state"))
			return
		}

		codeVerifier, err := utils.GenerateRandomString(43)
		if err != nil {
			response.Error(ctx, response.BadRequest("failed to generate code verifier"))
			return
		}

		url := h.oauthConfig.AuthCodeURL(
			state,
			oauth2.AccessTypeOffline,
			oauth2.S256ChallengeOption(codeVerifier),
		)

		isProd := h.cfg.AppEnv == "production"

		ctx.SetCookie("google_oauth_state", state, 600, "/", "", isProd, true)
		ctx.SetCookie("google_code_verifier", codeVerifier, 600, "/", "", isProd, true)

		ctx.Redirect(http.StatusFound, url)
	}
}

func (h *AuthHandler) GoogleCallback() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		code := ctx.Query("code")
		state := ctx.Query("state")

		if code == "" || state == "" {
			response.Error(ctx, response.BadRequest("missing authorization code or state"))
			return
		}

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

		isProd := h.cfg.AppEnv == "production"
		ctx.SetCookie("google_oauth_state", "", -1, "/", "", isProd, true)
		ctx.SetCookie("google_code_verifier", "", -1, "/", "", isProd, true)

		if state != storedState {
			response.Error(ctx, response.BadRequest("invalid state parameter (CSRF protection failed)"))
			return
		}

		token, err := h.oauthConfig.Exchange(
			ctx.Request.Context(),
			code,
			oauth2.VerifierOption(codeVerifier),
		)
		if err != nil {
			response.Error(ctx, response.BadRequest("failed to exchange code for token: "+err.Error()))
			return
		}

		client := h.oauthConfig.Client(ctx.Request.Context(), token)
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
		res, err := h.authService.RegisterWithGoogle(ctx.Request.Context(), googleUser.ID, googleUser.Name, googleUser.Email, googleUser.Picture, ip, userAgent)
		if err != nil {
			response.Error(ctx, err)
			return
		}

		if h.cfg.FrontendOAuthCallbackURL == "" {
			response.Error(ctx, response.BadRequest("FRONTEND_OAUTH_CALLBACK_URL is not configured"))
			return
		}
		frontendURL, err := url.Parse(h.cfg.FrontendOAuthCallbackURL)
		if err != nil || frontendURL.Scheme == "" || frontendURL.Host == "" {
			response.Error(ctx, response.BadRequest("FRONTEND_OAUTH_CALLBACK_URL must be an absolute URL"))
			return
		}

		handoffCode, err := utils.GenerateRandomString(32)
		if err != nil {
			response.Error(ctx, response.BadRequest("failed to create OAuth handoff"))
			return
		}
		if err := h.authService.CreateOAuthHandoff(ctx.Request.Context(), res, handoffCode); err != nil {
			response.Error(ctx, response.BadRequest("failed to create OAuth handoff"))
			return
		}

		query := frontendURL.Query()
		query.Set("oauth_code", handoffCode)
		frontendURL.RawQuery = query.Encode()
		ctx.Redirect(http.StatusFound, frontendURL.String())
	}
}

func (h *AuthHandler) GoogleOAuthExchange() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var request OAuthCodeExchangeRequest
		if err := ctx.ShouldBindJSON(&request); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		result, err := h.authService.ConsumeOAuthHandoff(ctx.Request.Context(), request.Code)
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid, expired, or already-used OAuth code"))
			return
		}
		response.JSON(ctx, http.StatusOK, "Google login successful", result)
	}
}
