package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/auth"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/config"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/database"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/handlers"
)

func main() {
	cfg, err := config.Load()

	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	pool, err := database.Connect(cfg.DatabaseURL)

	if err != nil {
		log.Fatal("Failed to connect to the database:", err)
	}

	defer pool.Close()

	router := gin.Default()
	router.SetTrustedProxies(nil)
	router.Use(func(ctx *gin.Context) {
		origin := ctx.GetHeader("Origin")
		if cfg.FrontendOrigin != "" && origin == cfg.FrontendOrigin {
			ctx.Header("Access-Control-Allow-Origin", origin)
			ctx.Header("Vary", "Origin")
			ctx.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			ctx.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		}
		if ctx.Request.Method == http.MethodOptions {
			ctx.Status(http.StatusNoContent)
			ctx.Abort()
			return
		}
		ctx.Next()
	})
	router.GET("/", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"message":  "Api is running",
			"status":   "success",
			"database": "connected",
		})
	})
	jwtManager := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTIssuer, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	oauthConfig := config.GetGoogleOAuthConfig(cfg.ClientID, cfg.ClientSecret, cfg.RedirectURL)
	router.GET("/auth/login/google", handlers.GoogleLoginHandler(oauthConfig, cfg))
	router.GET("/auth/callback/google", handlers.GoogleCallbackHandler(pool, oauthConfig, cfg, jwtManager))
	router.POST("/auth/google/exchange", handlers.GoogleOAuthExchangeHandler(pool, cfg))
	router.POST("/auth/register", handlers.RegisterWithPasswordHandler(pool, jwtManager, cfg))
	router.POST("/auth/login", handlers.LoginWithPasswordHandler(pool, jwtManager, cfg))

	router.Run(":" + cfg.Port)
}
