package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/handlers"
)

func RegisterPublicRoutes(rg *gin.RouterGroup, collectionHandler *handlers.CollectionHandler) {
	rg.GET("/artworks", collectionHandler.ListPublicArtworks())
	rg.GET("/artworks/:slug", collectionHandler.GetPublicArtwork())
	rg.GET("/tags", collectionHandler.ListPublicTags())
	rg.GET("/artists", collectionHandler.ListPublicArtists())
	rg.GET("/artists/:user_name", collectionHandler.GetPublicArtistPortfolio())
	rg.GET("/collections", collectionHandler.ListPublicCollections())
	rg.GET("/collections/:slug", collectionHandler.GetPublicCollection())
	rg.GET("/featured", collectionHandler.GetPublicFeatured())
}
