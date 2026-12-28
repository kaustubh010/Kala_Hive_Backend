package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/auth"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/handlers"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/middleware"
)

// RegisterFileRoutes exposes general authenticated file upload for any user role
// (BUYER uploading sample artworks before applying, ARTIST uploading artworks, ADMIN uploading assets).
func RegisterFileRoutes(rg *gin.RouterGroup, fileHandler *handlers.FileHandler, jwtManager *auth.JWTManager) {
	files := rg.Group("/files")
	files.Use(middleware.RequireAuth(jwtManager))
	{
		files.POST("/upload", fileHandler.Upload())
	}
}
