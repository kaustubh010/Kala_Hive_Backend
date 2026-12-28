package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/auth"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/handlers"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/middleware"
)

func RegisterAdminRoutes(rg *gin.RouterGroup, adminHandler *handlers.AdminHandler, jwtManager *auth.JWTManager) {
	admin := rg.Group("/admin")
	admin.Use(middleware.RequireAuth(jwtManager), middleware.RequireRole("ADMIN"))
	{
		admin.GET("/users", adminHandler.ListUsers())
		admin.GET("/users/:id", adminHandler.GetUser())
		admin.PATCH("/users/:id/status", adminHandler.UpdateUserStatus())

		admin.GET("/verification-requests", adminHandler.ListVerificationRequests())
		admin.GET("/verification-requests/:id", adminHandler.GetVerificationRequest())
		admin.PATCH("/verification-requests/:id/review", adminHandler.ReviewVerificationRequest())

		admin.GET("/artworks", adminHandler.ListArtworks())
		admin.PATCH("/artworks/:id/status", adminHandler.UpdateArtworkStatus())

		admin.GET("/audit-logs", adminHandler.ListAuditLogs())
	}
}
