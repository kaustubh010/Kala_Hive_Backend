package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/auth"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/middleware"
)

func RegisterBuyerRoutes(rg *gin.RouterGroup, jwtManager *auth.JWTManager) {
	buyer := rg.Group("/buyer")
	buyer.Use(middleware.RequireAuth(jwtManager), middleware.RequireRole("BUYER"))
	{
		// Buyer routes will be added here (e.g. browsing orders, purchase history, cart management)
	}
}
