package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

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

type CollectionCreateRequest struct {
	Name          string  `json:"name" binding:"required"`
	Description   *string `json:"description"`
	CoverImageURL *string `json:"cover_image_url"`
	IsPublic      *bool   `json:"is_public"`
}

type CollectionUpdateRequest struct {
	Name          *string `json:"name"`
	Description   *string `json:"description"`
	CoverImageURL *string `json:"cover_image_url"`
	IsPublic      *bool   `json:"is_public"`
}

type CollectionArtworkOrderInput struct {
	ArtworkID    uuid.UUID `json:"artwork_id" binding:"required"`
	DisplayOrder int       `json:"display_order"`
}

type CollectionArtworksRequest struct {
	Artworks []CollectionArtworkOrderInput `json:"artworks" binding:"required"`
}

type FeaturedCreateRequest struct {
	ItemType models.FeaturedItemType `json:"item_type" binding:"required"`
	ItemID   uuid.UUID               `json:"item_id" binding:"required"`
	Position int                     `json:"position"`
	StartsAt *time.Time              `json:"starts_at"`
	EndsAt   *time.Time              `json:"ends_at"`
	IsActive *bool                   `json:"is_active"`
}

type FeaturedUpdateRequest struct {
	Position *int       `json:"position"`
	StartsAt *time.Time `json:"starts_at"`
	EndsAt   *time.Time `json:"ends_at"`
	IsActive *bool      `json:"is_active"`
}

type CollectionHandler struct {
	service *services.CollectionService
	pool    *pgxpool.Pool
}

func NewCollectionHandler(service *services.CollectionService, pool *pgxpool.Pool) *CollectionHandler {
	return &CollectionHandler{service: service, pool: pool}
}

// ---------- Artist Collection Endpoints ----------

func (h *CollectionHandler) CreateCollection() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		var req CollectionCreateRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		c, err := h.service.CreateCollection(ctx.Request.Context(), subject.ID, req.Name, req.Description, req.CoverImageURL, req.IsPublic)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusCreated, "Collection created successfully", c)
	}
}

func (h *CollectionHandler) ListArtistCollections() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		items, err := h.service.ListArtistCollections(ctx.Request.Context(), subject.ID)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "ok", items)
	}
}

func (h *CollectionHandler) GetArtistCollection() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		id, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid collection id"))
			return
		}
		detail, err := h.service.GetArtistCollectionDetail(ctx.Request.Context(), subject.ID, id)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "ok", detail)
	}
}

func (h *CollectionHandler) UpdateCollection() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		id, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid collection id"))
			return
		}
		var req CollectionUpdateRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		c, err := h.service.UpdateCollection(ctx.Request.Context(), subject.ID, id, req.Name, req.Description, req.CoverImageURL, req.IsPublic)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Collection updated successfully", c)
	}
}

func (h *CollectionHandler) DeleteCollection() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		id, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid collection id"))
			return
		}
		if err := h.service.DeleteCollection(ctx.Request.Context(), subject.ID, id); err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Collection deleted successfully", nil)
	}
}

func (h *CollectionHandler) AddArtworksToCollection() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		id, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid collection id"))
			return
		}
		var req CollectionArtworksRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		orders := make([]repository.CollectionArtworkOrder, 0, len(req.Artworks))
		for i, item := range req.Artworks {
			order := item.DisplayOrder
			if order == 0 && i > 0 {
				order = i
			}
			orders = append(orders, repository.CollectionArtworkOrder{
				ArtworkID:    item.ArtworkID,
				DisplayOrder: order,
			})
		}
		detail, err := h.service.AddOrReorderArtworks(ctx.Request.Context(), subject.ID, id, orders)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Collection artworks updated", detail)
	}
}

func (h *CollectionHandler) RemoveArtworkFromCollection() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		collectionID, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid collection id"))
			return
		}
		artworkID, err := uuid.Parse(ctx.Param("artwork_id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid artwork_id"))
			return
		}
		if err := h.service.RemoveArtworkFromCollection(ctx.Request.Context(), subject.ID, collectionID, artworkID); err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Artwork removed from collection", nil)
	}
}

// ---------- Public Discovery Endpoints ----------

func (h *CollectionHandler) ListPublicArtworks() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		page, limit, offset := utils.ParsePagination(ctx)
		f := repository.ArtworkSearchFilter{
			Sort:   ctx.Query("sort"),
			Limit:  limit,
			Offset: offset,
		}
		if raw := strings.TrimSpace(ctx.Query("q")); raw != "" {
			f.Query = &raw
		}
		if raw := strings.TrimSpace(ctx.Query("min_price")); raw != "" {
			v, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				response.Error(ctx, response.BadRequest("min_price must be a valid integer (paise)"))
				return
			}
			f.MinPrice = &v
		}
		if raw := strings.TrimSpace(ctx.Query("max_price")); raw != "" {
			v, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				response.Error(ctx, response.BadRequest("max_price must be a valid integer (paise)"))
				return
			}
			f.MaxPrice = &v
		}
		if raw := strings.TrimSpace(ctx.Query("style")); raw != "" {
			f.Style = &raw
		}
		if raw := strings.TrimSpace(ctx.Query("medium")); raw != "" {
			f.Medium = &raw
		}
		if raw := strings.TrimSpace(ctx.Query("artist_id")); raw != "" {
			id, err := uuid.Parse(raw)
			if err != nil {
				response.Error(ctx, response.BadRequest("invalid artist_id UUID"))
				return
			}
			f.ArtistID = &id
		}
		if raw := strings.TrimSpace(ctx.Query("artist")); raw != "" {
			f.ArtistUserName = &raw
		}
		if raw := strings.TrimSpace(ctx.Query("collection")); raw != "" {
			f.CollectionSlug = &raw
		}
		if raw := strings.TrimSpace(ctx.Query("availability")); raw != "" {
			upper := strings.ToUpper(raw)
			switch upper {
			case "AVAILABLE", "PUBLISHED", "SOLD", "ALL":
				f.Availability = &upper
			default:
				response.Error(ctx, response.BadRequest("invalid availability: must be available, published, sold, or all"))
				return
			}
		}
		if raw := strings.TrimSpace(ctx.Query("featured")); raw != "" {
			b, err := strconv.ParseBool(raw)
			if err != nil {
				response.Error(ctx, response.BadRequest("featured must be true or false"))
				return
			}
			f.FeaturedOnly = &b
		}
		if raw := strings.TrimSpace(ctx.Query("tags")); raw != "" {
			for _, part := range strings.Split(raw, ",") {
				t := strings.TrimSpace(part)
				if t == "" {
					continue
				}
				if id, err := uuid.Parse(t); err == nil {
					f.TagIDs = append(f.TagIDs, id)
				} else {
					f.TagSlugs = append(f.TagSlugs, strings.ToLower(t))
				}
			}
		}
		if f.Sort != "" {
			switch strings.ToLower(f.Sort) {
			case "price_asc", "price_desc", "newest", "popularity", "recently_added":
			default:
				response.Error(ctx, response.BadRequest("invalid sort: must be price_asc, price_desc, newest, popularity, or recently_added"))
				return
			}
		}

		items, total, err := h.service.SearchArtworks(ctx.Request.Context(), f)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.Paginated(ctx, http.StatusOK, "ok", items, utils.BuildPaginationMeta(page, limit, total))
	}
}

func (h *CollectionHandler) GetPublicArtwork() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		slug := strings.TrimSpace(ctx.Param("slug"))
		if slug == "" {
			response.Error(ctx, response.BadRequest("artwork slug is required"))
			return
		}
		item, err := h.service.GetPublicArtworkBySlug(ctx.Request.Context(), slug)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "ok", item)
	}
}

func (h *CollectionHandler) ListPublicTags() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var category *string
		if raw := strings.TrimSpace(ctx.Query("category")); raw != "" {
			lower := strings.ToLower(raw)
			switch models.TagCategory(lower) {
			case models.TagCategoryStyle, models.TagCategoryMedium, models.TagCategoryTheme, models.TagCategoryOther:
				category = &lower
			default:
				response.Error(ctx, response.BadRequest("invalid category filter: must be style, medium, theme, or other"))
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

func (h *CollectionHandler) ListPublicArtists() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var search *string
		if raw := strings.TrimSpace(ctx.Query("q")); raw != "" {
			search = &raw
		}
		page, limit, offset := utils.ParsePagination(ctx)
		items, total, err := h.service.ListPublicArtists(ctx.Request.Context(), search, limit, offset)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.Paginated(ctx, http.StatusOK, "ok", items, utils.BuildPaginationMeta(page, limit, total))
	}
}

func (h *CollectionHandler) GetPublicArtistPortfolio() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userName := strings.TrimSpace(ctx.Param("user_name"))
		if userName == "" {
			response.Error(ctx, response.BadRequest("user_name is required"))
			return
		}
		portfolio, err := h.service.GetPublicArtistPortfolio(ctx.Request.Context(), userName)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "ok", portfolio)
	}
}

func (h *CollectionHandler) ListPublicCollections() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var search *string
		if raw := strings.TrimSpace(ctx.Query("q")); raw != "" {
			search = &raw
		}
		var artistID *uuid.UUID
		if raw := strings.TrimSpace(ctx.Query("artist_id")); raw != "" {
			parsed, err := uuid.Parse(raw)
			if err != nil {
				response.Error(ctx, response.BadRequest("invalid artist_id UUID"))
				return
			}
			artistID = &parsed
		}
		page, limit, offset := utils.ParsePagination(ctx)
		items, total, err := h.service.ListPublicCollections(ctx.Request.Context(), search, artistID, limit, offset)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.Paginated(ctx, http.StatusOK, "ok", items, utils.BuildPaginationMeta(page, limit, total))
	}
}

func (h *CollectionHandler) GetPublicCollection() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		slug := strings.TrimSpace(ctx.Param("slug"))
		if slug == "" {
			response.Error(ctx, response.BadRequest("collection slug is required"))
			return
		}
		detail, err := h.service.GetPublicCollectionBySlug(ctx.Request.Context(), slug)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "ok", detail)
	}
}

func (h *CollectionHandler) GetPublicFeatured() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		res, err := h.service.GetActiveFeatured(ctx.Request.Context())
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "ok", res)
	}
}

// ---------- Admin Featured Content Endpoints ----------

func (h *CollectionHandler) ListFeaturedAdmin() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var itemType *string
		if raw := strings.TrimSpace(ctx.Query("item_type")); raw != "" {
			lower := strings.ToLower(raw)
			if lower != "artist" && lower != "artwork" {
				response.Error(ctx, response.BadRequest("invalid item_type filter: must be artist or artwork"))
				return
			}
			itemType = &lower
		}
		var isActive *bool
		if raw := strings.TrimSpace(ctx.Query("is_active")); raw != "" {
			b, err := strconv.ParseBool(raw)
			if err != nil {
				response.Error(ctx, response.BadRequest("is_active must be true or false"))
				return
			}
			isActive = &b
		}
		page, limit, offset := utils.ParsePagination(ctx)
		items, total, err := h.service.ListFeaturedAdmin(ctx.Request.Context(), itemType, isActive, limit, offset)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.Paginated(ctx, http.StatusOK, "ok", items, utils.BuildPaginationMeta(page, limit, total))
	}
}

func (h *CollectionHandler) CreateFeatured() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		admin, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		var req FeaturedCreateRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		fi, err := h.service.CreateFeatured(
			ctx.Request.Context(),
			admin.ID,
			models.FeaturedItemType(strings.ToLower(string(req.ItemType))),
			req.ItemID,
			req.Position,
			req.StartsAt,
			req.EndsAt,
			req.IsActive,
		)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusCreated, "Featured item created", fi)
	}
}

func (h *CollectionHandler) UpdateFeatured() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		admin, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		id, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid featured item id"))
			return
		}
		var req FeaturedUpdateRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		fi, err := h.service.UpdateFeatured(ctx.Request.Context(), admin.ID, id, req.Position, req.StartsAt, req.EndsAt, req.IsActive)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Featured item updated", fi)
	}
}

func (h *CollectionHandler) DeleteFeatured() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		admin, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		id, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid featured item id"))
			return
		}
		if err := h.service.DeleteFeatured(ctx.Request.Context(), admin.ID, id); err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Featured item removed", nil)
	}
}
