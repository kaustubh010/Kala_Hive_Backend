package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/response"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/services"
)

type ArtworkCreateRequest struct {
	Title       string      `json:"title" binding:"required"`
	Description string      `json:"description"`
	TagIds      []uuid.UUID `json:"tags"`
	ImageIds    []uuid.UUID `json:"images" binding:"required"`
}

type ArtistHandler struct {
	artistService *services.ArtistService
}

func NewArtistHandler(artistService *services.ArtistService) *ArtistHandler {
	return &ArtistHandler{
		artistService: artistService,
	}
}

func (h *ArtistHandler) CreateArtwork() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		response.JSON(ctx, http.StatusNotImplemented, "Create artwork not implemented", nil)
	}
}

func (h *ArtistHandler) UpdateArtwork() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		response.JSON(ctx, http.StatusNotImplemented, "Update artwork not implemented", nil)
	}
}

func (h *ArtistHandler) DeleteArtwork() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		response.JSON(ctx, http.StatusNotImplemented, "Delete artwork not implemented", nil)
	}
}
