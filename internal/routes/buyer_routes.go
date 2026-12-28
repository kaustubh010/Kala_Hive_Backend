package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/auth"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/handlers"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/middleware"
)

func RegisterBuyerRoutes(rg *gin.RouterGroup, commerceHandler *handlers.CommerceHandler, jwtManager *auth.JWTManager) {
	buyer := rg.Group("/buyer")
	buyer.Use(middleware.RequireAuth(jwtManager), middleware.RequireRole("BUYER"))
	{
		buyer.GET("/favorites", commerceHandler.ListFavorites())
		buyer.POST("/favorites/:artwork_id", commerceHandler.AddFavorite())
		buyer.DELETE("/favorites/:artwork_id", commerceHandler.RemoveFavorite())

		buyer.GET("/cart", commerceHandler.GetCart())
		buyer.POST("/cart/items", commerceHandler.AddCartItem())
		buyer.PATCH("/cart/items/:artwork_id", commerceHandler.UpdateCartItem())
		buyer.DELETE("/cart/items/:artwork_id", commerceHandler.RemoveCartItem())

		buyer.GET("/addresses", commerceHandler.ListAddresses())
		buyer.POST("/addresses", commerceHandler.CreateAddress())
		buyer.PUT("/addresses/:id", commerceHandler.UpdateAddress())
		buyer.DELETE("/addresses/:id", commerceHandler.DeleteAddress())

		buyer.POST("/coupons/validate", commerceHandler.ValidateCoupon())

		buyer.POST("/orders", commerceHandler.PlaceOrder())
		buyer.GET("/orders", commerceHandler.ListBuyerOrders())
		buyer.GET("/orders/:id", commerceHandler.GetBuyerOrder())
		buyer.POST("/orders/:id/cancel", commerceHandler.CancelBuyerOrder())
	}
}
