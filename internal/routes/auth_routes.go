package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/handlers"
)

func RegisterAuthRoutes(rg *gin.RouterGroup, authHandler *handlers.AuthHandler) {
	auth := rg.Group("/auth")
	{
		auth.GET("/login/google", authHandler.GoogleLogin())
		auth.GET("/callback/google", authHandler.GoogleCallback())
		auth.POST("/google/exchange", authHandler.GoogleOAuthExchange())
		auth.POST("/register", authHandler.RegisterWithPassword())
		auth.POST("/login", authHandler.LoginWithPassword())
	}
}
