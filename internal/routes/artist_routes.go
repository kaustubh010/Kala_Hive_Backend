package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/auth"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/handlers"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/middleware"
)

func RegisterArtistRoutes(rg *gin.RouterGroup, artistHandler *handlers.ArtistHandler, jwtManager *auth.JWTManager) {
	// Buyer-only onboarding endpoint to apply as an artist
	apply := rg.Group("/artist")
	apply.Use(middleware.RequireAuth(jwtManager), middleware.RequireRole("BUYER"))
	{
		apply.POST("/apply", artistHandler.Apply())
	}

	// Artist-only endpoints
	artist := rg.Group("/artist")
	artist.Use(middleware.RequireAuth(jwtManager), middleware.RequireRole("ARTIST"))
	{
		artist.GET("/profile", artistHandler.GetProfile())
		artist.PUT("/profile", artistHandler.UpdateProfile())
		artist.POST("/verification-requests", artistHandler.SubmitVerificationRequest())
		artist.GET("/verification-requests", artistHandler.ListVerificationRequests())
		artist.GET("/verification-requests/:id", artistHandler.GetVerificationRequest())
		artist.GET("/dashboard", artistHandler.GetDashboard())

		artist.POST("/artworks", artistHandler.CreateArtwork())
		artist.GET("/artworks", artistHandler.ListArtworks())
		artist.GET("/artworks/:id", artistHandler.GetArtwork())
		artist.PUT("/artworks/:id", artistHandler.UpdateArtwork())
		artist.PATCH("/artworks/:id/status", artistHandler.UpdateArtworkStatus())
		artist.DELETE("/artworks/:id", artistHandler.DeleteArtwork())

		artist.POST("/tags", artistHandler.CreateTag())
		artist.GET("/tags", artistHandler.GetTags())
	}
}
