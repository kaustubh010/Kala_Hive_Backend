package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/auth"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/middleware"
)

func RegisterAdminRoutes(rg *gin.RouterGroup, jwtManager *auth.JWTManager) {
	admin := rg.Group("/admin")
	admin.Use(middleware.RequireAuth(jwtManager), middleware.RequireRole("ADMIN"))
	{
		// Admin routes will be added here (e.g. user management, platform analytics, content moderation)
	}
}
