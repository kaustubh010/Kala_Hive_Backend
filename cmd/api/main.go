package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/auth"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/config"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/database"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/handlers"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/repository"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/routes"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/services"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/storage"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	pool, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to the database:", err)
	}
	defer pool.Close()

	// Authentication Manager & OAuth configuration
	jwtManager := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTIssuer, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	oauthConfig := config.GetGoogleOAuthConfig(cfg.ClientID, cfg.ClientSecret, cfg.RedirectURL)

	// Storage & Repositories
	store := storage.NewLocalStore(
		cfg.LocalUploadDir,
		cfg.PublicBaseURL,
		cfg.MaxUploadBytes,
	)
	fileRepo := repository.NewFileRepository(pool)

	// Services
	authService := services.NewAuthService(pool, cfg, jwtManager)
	artistService := services.NewArtistService(pool, authService)
	adminService := services.NewAdminService(pool)
	collectionService := services.NewCollectionService(pool)
	commerceService := services.NewCommerceService(pool)
	fileService := services.NewFileService(store, fileRepo)

	// Handlers
	authHandler := handlers.NewAuthHandler(authService, oauthConfig, cfg)
	artistHandler := handlers.NewArtistHandler(artistService, pool)
	adminHandler := handlers.NewAdminHandler(adminService)
	collectionHandler := handlers.NewCollectionHandler(collectionService, pool)
	commerceHandler := handlers.NewCommerceHandler(commerceService)
	fileHandler := handlers.NewFileHandler(fileService)

	// Setup Router and Route Groups
	router := gin.Default()
	routes.Setup(router, routes.RouterDependencies{
		Config:            cfg,
		Pool:              pool,
		JWTManager:        jwtManager,
		AuthHandler:       authHandler,
		ArtistHandler:     artistHandler,
		AdminHandler:      adminHandler,
		CollectionHandler: collectionHandler,
		CommerceHandler:   commerceHandler,
		FileHandler:       fileHandler,
	})

	log.Printf("Server running on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
