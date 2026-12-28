package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/middleware"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/models"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/repository"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/response"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/services"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/utils"
)

type ArtworkCreateRequest struct {
	Title       string        `json:"title" binding:"required"`
	Description *string       `json:"description"`
	Price       *int64        `json:"price"`
	Currency    string        `json:"currency"`
	Medium      *string       `json:"medium"`
	Style       *string       `json:"style"`
	Status      models.Status `json:"status"`
	TagIds      []uuid.UUID   `json:"tags"`
	ImageIds    []uuid.UUID   `json:"images" binding:"required"`
}

type ArtworkUpdateRequest struct {
	Title       *string     `json:"title"`
	Description *string     `json:"description"`
	Price       *int64      `json:"price"`
	Currency    *string     `json:"currency"`
	Medium      *string     `json:"medium"`
	Style       *string     `json:"style"`
	TagIds      []uuid.UUID `json:"tags"`
	ImageIds    []uuid.UUID `json:"images"`
}

type ArtworkStatusRequest struct {
	Status models.Status `json:"status" binding:"required"`
}

type TagCreateRequest struct {
	Name     string             `json:"name" binding:"required"`
	Slug     string             `json:"slug"`
	Category models.TagCategory `json:"category"`
}

type ArtistApplyRequest struct {
	Bio               *string  `json:"bio"`
	CoverImageURL     *string  `json:"cover_image_url"`
	InstagramHandle   *string  `json:"instagram_handle"`
	YoutubeHandle     *string  `json:"youtube_handle"`
	WebsiteURL        *string  `json:"website_url"`
	PortfolioTags     []string `json:"portfolio_tags"`
	SampleArtworkURLs []string `json:"sample_artwork_urls"`
}

type ArtistProfileUpdateRequest struct {
	Bio             *string  `json:"bio"`
	CoverImageURL   *string  `json:"cover_image_url"`
	InstagramHandle *string  `json:"instagram_handle"`
	YoutubeHandle   *string  `json:"youtube_handle"`
	WebsiteURL      *string  `json:"website_url"`
	PortfolioTags   []string `json:"portfolio_tags"`
}

type CreateVerificationRequestBody struct {
	SampleArtworkURLs []string `json:"sample_artwork_urls" binding:"required"`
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

func (h *ArtistHandler) Apply() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		var req ArtistApplyRequest
		if ctx.Request.ContentLength > 0 {
			if err := ctx.ShouldBindJSON(&req); err != nil {
				response.Error(ctx, response.BadRequest(err.Error()))
				return
			}
		}
		res, err := h.artistService.ApplyAsArtist(
			ctx.Request.Context(),
			subject.ID,
			services.ArtistApplyInput{
				Bio:               req.Bio,
				CoverImageURL:     req.CoverImageURL,
				InstagramHandle:   req.InstagramHandle,
				YoutubeHandle:     req.YoutubeHandle,
				WebsiteURL:        req.WebsiteURL,
				PortfolioTags:     req.PortfolioTags,
				SampleArtworkURLs: req.SampleArtworkURLs,
			},
			ctx.ClientIP(),
			ctx.GetHeader("User-Agent"),
		)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusCreated, "Artist application submitted successfully", res)
	}
}

func (h *ArtistHandler) GetProfile() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		profile, err := h.artistService.GetProfile(ctx.Request.Context(), subject.ID)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "ok", profile)
	}
}

func (h *ArtistHandler) UpdateProfile() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		var req ArtistProfileUpdateRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		profile, err := h.artistService.UpdateProfile(
			ctx.Request.Context(),
			subject.ID,
			req.Bio,
			req.CoverImageURL,
			req.InstagramHandle,
			req.YoutubeHandle,
			req.WebsiteURL,
			req.PortfolioTags,
		)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Artist profile updated", profile)
	}
}

func (h *ArtistHandler) SubmitVerificationRequest() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		var req CreateVerificationRequestBody
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		created, err := h.artistService.SubmitVerificationRequest(ctx.Request.Context(), subject.ID, req.SampleArtworkURLs)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusCreated, "Verification request submitted", created)
	}
}

func (h *ArtistHandler) ListVerificationRequests() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		items, err := h.artistService.ListVerificationRequests(ctx.Request.Context(), subject.ID)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "ok", items)
	}
}

func (h *ArtistHandler) GetVerificationRequest() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		requestID, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid verification request id"))
			return
		}
		item, err := h.artistService.GetVerificationRequest(ctx.Request.Context(), subject.ID, requestID)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "ok", item)
	}
}

func (h *ArtistHandler) GetDashboard() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		dash, err := h.artistService.GetDashboard(ctx.Request.Context(), subject.ID)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "ok", dash)
	}
}

func (h *ArtistHandler) CreateTag() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req TagCreateRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		name := strings.TrimSpace(req.Name)
		if name == "" {
			response.Error(ctx, response.BadRequest("name is required"))
			return
		}
		slug := utils.Slugify(req.Slug)
		if slug == "" {
			slug = utils.Slugify(name)
		}
		if slug == "" {
			response.Error(ctx, response.BadRequest("unable to derive valid slug"))
			return
		}
		category := req.Category
		if category == "" {
			category = models.TagCategoryOther
		}
		switch category {
		case models.TagCategoryStyle, models.TagCategoryMedium, models.TagCategoryTheme, models.TagCategoryOther:
		default:
			response.Error(ctx, response.BadRequest("category must be one of: style, medium, theme, other"))
			return
		}
		tag, err := repository.CreateTag(h.pool, name, slug, category)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
				response.Error(ctx, response.Conflict("Tag with this name or slug is already registered"))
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
		var category *string
		if raw := strings.TrimSpace(ctx.Query("category")); raw != "" {
			lower := strings.ToLower(raw)
			switch models.TagCategory(lower) {
			case models.TagCategoryStyle, models.TagCategoryMedium, models.TagCategoryTheme, models.TagCategoryOther:
				category = &lower
			default:
				response.Error(ctx, response.BadRequest("invalid category filter: must be one of style, medium, theme, other"))
				return
			}
		}
		tags, err := repository.FetchAllTags(h.pool, category)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "ok", tags)
	}
}

func (h *ArtistHandler) CreateArtwork() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req ArtworkCreateRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		res, err := h.artistService.CreateArtwork(
			subject.ID,
			req.Title,
			req.Description,
			req.Price,
			req.Currency,
			req.Medium,
			req.Style,
			req.Status,
			req.ImageIds,
			req.TagIds,
		)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusCreated, "Artwork Created Successfully", res)
	}
}

func (h *ArtistHandler) ListArtworks() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		var status *string
		if raw := strings.TrimSpace(ctx.Query("status")); raw != "" {
			upper := strings.ToUpper(raw)
			switch models.Status(upper) {
			case models.StatusDraft, models.StatusPublished, models.StatusSold, models.StatusArchived:
				status = &upper
			default:
				response.Error(ctx, response.BadRequest("invalid status filter: must be one of DRAFT, PUBLISHED, SOLD, ARCHIVED"))
				return
			}
		}
		page, limit, offset := utils.ParsePagination(ctx)
		items, total, err := h.artistService.ListArtworks(ctx.Request.Context(), subject.ID, status, limit, offset)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.Paginated(ctx, http.StatusOK, "ok", items, utils.BuildPaginationMeta(page, limit, total))
	}
}

func (h *ArtistHandler) GetArtwork() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		artworkID, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid artwork id"))
			return
		}
		item, err := h.artistService.GetArtwork(ctx.Request.Context(), subject.ID, artworkID)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "ok", item)
	}
}

func (h *ArtistHandler) UpdateArtwork() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		artworkID, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid artwork id"))
			return
		}
		var req ArtworkUpdateRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		res, err := h.artistService.UpdateArtwork(
			ctx.Request.Context(),
			subject.ID,
			artworkID,
			req.Title,
			req.Description,
			req.Price,
			req.Currency,
			req.Medium,
			req.Style,
			req.TagIds,
			req.ImageIds,
		)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Artwork updated successfully", res)
	}
}

func (h *ArtistHandler) UpdateArtworkStatus() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		artworkID, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid artwork id"))
			return
		}
		var req ArtworkStatusRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		artwork, err := h.artistService.UpdateArtworkStatus(ctx.Request.Context(), subject.ID, artworkID, models.Status(strings.ToUpper(string(req.Status))))
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Artwork status updated", artwork)
	}
}

func (h *ArtistHandler) DeleteArtwork() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		artworkID, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid artwork id"))
			return
		}
		if err := h.artistService.DeleteArtwork(ctx.Request.Context(), subject.ID, artworkID); err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Artwork deleted successfully", nil)
	}
}
