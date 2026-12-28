package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/auth"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/handlers"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/middleware"
)

func RegisterAuthRoutes(rg *gin.RouterGroup, authHandler *handlers.AuthHandler, jwtManager *auth.JWTManager) {
	authGroup := rg.Group("/auth")
	{
		authGroup.GET("/login/google", authHandler.GoogleLogin())
		authGroup.GET("/callback/google", authHandler.GoogleCallback())
		authGroup.POST("/google/exchange", authHandler.GoogleOAuthExchange())
		authGroup.POST("/register", authHandler.RegisterWithPassword())
		authGroup.POST("/login", authHandler.LoginWithPassword())
		authGroup.POST("/refresh", authHandler.Refresh())
		authGroup.POST("/email/verify", authHandler.VerifyEmail())

		protected := authGroup.Group("")
		protected.Use(middleware.RequireAuth(jwtManager))
		{
			protected.POST("/logout", authHandler.Logout())
			protected.POST("/logout-all", authHandler.LogoutAll())
			protected.GET("/me", authHandler.GetMe())
			protected.PATCH("/me", authHandler.UpdateMe())
			protected.POST("/password/change", authHandler.ChangePassword())
		}
	}
}
