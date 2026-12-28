package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/auth"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/config"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/handlers"
)

type RouterDependencies struct {
	Config        *config.Config
	JWTManager    *auth.JWTManager
	AuthHandler   *handlers.AuthHandler
	ArtistHandler *handlers.ArtistHandler
	FileHandler   *handlers.FileHandler
}

func Setup(router *gin.Engine, deps RouterDependencies) {
	router.SetTrustedProxies(nil)
	router.Static("/uploads", deps.Config.LocalUploadDir)

	// Global CORS Middleware
	router.Use(func(ctx *gin.Context) {
		origin := ctx.GetHeader("Origin")
		if deps.Config.FrontendOrigin != "" && origin == deps.Config.FrontendOrigin {
			ctx.Header("Access-Control-Allow-Origin", origin)
			ctx.Header("Vary", "Origin")
			ctx.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			ctx.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		}
		if ctx.Request.Method == http.MethodOptions {
			ctx.Status(http.StatusNoContent)
			ctx.Abort()
			return
		}
		ctx.Next()
	})

	// Health Check Root Endpoint
	router.GET("/", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"message":  "Api is running",
			"status":   "success",
			"database": "connected",
		})
	})

	// Root Router Group
	apiGroup := router.Group("")

	// Register modular route groups
	RegisterSwaggerRoutes(router)
	RegisterAuthRoutes(apiGroup, deps.AuthHandler)
	RegisterArtistRoutes(apiGroup, deps.ArtistHandler, deps.FileHandler, deps.JWTManager)
	RegisterBuyerRoutes(apiGroup, deps.JWTManager)
	RegisterAdminRoutes(apiGroup, deps.JWTManager)
}
