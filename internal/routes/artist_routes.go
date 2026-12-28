package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/auth"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/handlers"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/middleware"
)

func RegisterArtistRoutes(rg *gin.RouterGroup, artistHandler *handlers.ArtistHandler, fileHandler *handlers.FileHandler, jwtManager *auth.JWTManager) {
	artist := rg.Group("/artist")
	artist.Use(middleware.RequireAuth(jwtManager), middleware.RequireRole("ARTIST"))
	{
		artist.POST("/artworks", artistHandler.CreateArtwork())
		artist.PUT("/artworks/:id", artistHandler.UpdateArtwork())
		artist.DELETE("/artworks/:id", artistHandler.DeleteArtwork())
		artist.POST("/upload", fileHandler.Upload())
		artist.POST("/tags", artistHandler.CreateTag())
		artist.GET("/tags", artistHandler.GetTags())
	}
}
