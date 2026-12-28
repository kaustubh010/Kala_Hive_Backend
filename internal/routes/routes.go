package routes

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/auth"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/config"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/handlers"
)

type RouterDependencies struct {
	Config            *config.Config
	Pool              *pgxpool.Pool
	JWTManager        *auth.JWTManager
	AuthHandler       *handlers.AuthHandler
	ArtistHandler     *handlers.ArtistHandler
	AdminHandler      *handlers.AdminHandler
	CollectionHandler *handlers.CollectionHandler
	CommerceHandler   *handlers.CommerceHandler
	FileHandler       *handlers.FileHandler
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
			ctx.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			ctx.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		}
		if ctx.Request.Method == http.MethodOptions {
			ctx.Status(http.StatusNoContent)
			ctx.Abort()
			return
		}
		ctx.Next()
	})

	// Health Check Root Endpoint (real DB ping)
	router.GET("/", func(ctx *gin.Context) {
		dbStatus := "connected"
		httpStatus := http.StatusOK
		if deps.Pool == nil {
			dbStatus = "disconnected"
			httpStatus = http.StatusServiceUnavailable
		} else {
			pingCtx, cancel := context.WithTimeout(ctx.Request.Context(), 2*time.Second)
			defer cancel()
			if err := deps.Pool.Ping(pingCtx); err != nil {
				dbStatus = "disconnected"
				httpStatus = http.StatusServiceUnavailable
			}
		}

		status := "success"
		message := "Api is running"
		if httpStatus != http.StatusOK {
			status = "error"
			message = "Database unreachable"
		}
		ctx.JSON(httpStatus, gin.H{
			"message":  message,
			"status":   status,
			"database": dbStatus,
		})
	})

	// Root Router Group
	apiGroup := router.Group("")

	// Register modular route groups
	RegisterSwaggerRoutes(router)
	RegisterPublicRoutes(apiGroup, deps.CollectionHandler)
	RegisterAuthRoutes(apiGroup, deps.AuthHandler, deps.JWTManager)
	RegisterFileRoutes(apiGroup, deps.FileHandler, deps.JWTManager)
	RegisterArtistRoutes(apiGroup, deps.ArtistHandler, deps.CollectionHandler, deps.CommerceHandler, deps.JWTManager)
	RegisterBuyerRoutes(apiGroup, deps.CommerceHandler, deps.JWTManager)
	RegisterAdminRoutes(apiGroup, deps.AdminHandler, deps.CollectionHandler, deps.CommerceHandler, deps.JWTManager)
}
