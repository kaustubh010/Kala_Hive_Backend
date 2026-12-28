package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/auth"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/handlers"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/middleware"
)

func RegisterArtistRoutes(
	rg *gin.RouterGroup,
	artistHandler *handlers.ArtistHandler,
	collectionHandler *handlers.CollectionHandler,
	commerceHandler *handlers.CommerceHandler,
	jwtManager *auth.JWTManager,
) {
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

		// Collections (Phase 2)
		artist.POST("/collections", collectionHandler.CreateCollection())
		artist.GET("/collections", collectionHandler.ListArtistCollections())
		artist.GET("/collections/:id", collectionHandler.GetArtistCollection())
		artist.PUT("/collections/:id", collectionHandler.UpdateCollection())
		artist.DELETE("/collections/:id", collectionHandler.DeleteCollection())
		artist.POST("/collections/:id/artworks", collectionHandler.AddArtworksToCollection())
		artist.DELETE("/collections/:id/artworks/:artwork_id", collectionHandler.RemoveArtworkFromCollection())

		// Artist Orders (Phase 3)
		artist.GET("/orders", commerceHandler.ListArtistOrders())
		artist.GET("/orders/:id", commerceHandler.GetArtistOrder())
		artist.PATCH("/orders/:id/status", commerceHandler.UpdateArtistOrderStatus())
	}
}
