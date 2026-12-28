package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/middleware"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/repository"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/response"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/services"
)

type ArtworkCreateRequest struct {
	Title       string      `json:"title" binding:"required"`
	Description string      `json:"description"`
	Price       int64        `json:"price"`
	TagIds      []uuid.UUID `json:"tags"`
	ImageIds    []uuid.UUID `json:"images" binding:"required"`
}

type TagCreateRequest struct {
	Name string `json:"name" binding:"required"`
}

type ArtistHandler struct {
	artistService *services.ArtistService
	pool          *pgxpool.Pool
}

func NewArtistHandler(artistService *services.ArtistService, pool *pgxpool.Pool) *ArtistHandler {
	return &ArtistHandler{
		artistService: artistService,
		pool:          pool,
	}
}

func (h *ArtistHandler) CreateTag() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var tagCreateRequest TagCreateRequest

		if err := ctx.BindJSON(&tagCreateRequest); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}

		tag, err := repository.CreateTag(h.pool, tagCreateRequest.Name)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
				response.Error(ctx, response.BadRequest("Tag with this name is already registered"))
				return
			}
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusCreated, "Tag Created Successfully", tag)
	}
}

func (h *ArtistHandler) GetTags() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		tags, err := repository.FetchAllTags(h.pool)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "ok", tags)
	}
}

func (h *ArtistHandler) CreateArtwork() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var createArtworkRequest ArtworkCreateRequest

		if err := ctx.BindJSON(&createArtworkRequest); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		subject, err := middleware.CurrentSubject(ctx)
		if !err {
			response.Error(ctx, response.BadRequest("Invalid Request"))
			return
		}

		res, error := h.artistService.CreateArtwork(subject.ID, createArtworkRequest.Title, createArtworkRequest.Description, createArtworkRequest.Price, createArtworkRequest.ImageIds, createArtworkRequest.TagIds)
		if error != nil {
			response.Error(ctx, response.BadRequest(error.Error()))
			return
		}
		response.JSON(ctx, http.StatusCreated, "Artwork Created Successfully", res)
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
