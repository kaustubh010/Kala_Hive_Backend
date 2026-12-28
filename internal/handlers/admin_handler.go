package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/middleware"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/models"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/response"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/services"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/utils"
)

type AdminUserStatusRequest struct {
	IsActive *bool `json:"is_active" binding:"required"`
}

type AdminVerificationReviewRequest struct {
	Status     models.VerificationStatus `json:"status" binding:"required"`
	AdminNotes *string                   `json:"admin_notes"`
}

type AdminArtworkStatusRequest struct {
	Status models.Status `json:"status" binding:"required"`
	Reason *string       `json:"reason"`
}

type AdminHandler struct {
	adminService *services.AdminService
}

func NewAdminHandler(adminService *services.AdminService) *AdminHandler {
	return &AdminHandler{adminService: adminService}
}

func (h *AdminHandler) ListUsers() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var role *string
		if raw := strings.TrimSpace(ctx.Query("role")); raw != "" {
			upper := strings.ToUpper(raw)
			switch models.UserRole(upper) {
			case models.RoleBuyer, models.RoleArtist, models.RoleAdmin:
				role = &upper
			default:
				response.Error(ctx, response.BadRequest("invalid role filter: must be one of BUYER, ARTIST, ADMIN"))
				return
			}
		}
		var isActive *bool
		if raw := strings.TrimSpace(ctx.Query("is_active")); raw != "" {
			parsed, err := strconv.ParseBool(raw)
			if err != nil {
				response.Error(ctx, response.BadRequest("is_active must be true or false"))
				return
			}
			isActive = &parsed
		}
		var search *string
		if raw := strings.TrimSpace(ctx.Query("search")); raw != "" {
			search = &raw
		}
		page, limit, offset := utils.ParsePagination(ctx)
		users, total, err := h.adminService.ListUsers(ctx.Request.Context(), role, isActive, search, limit, offset)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.Paginated(ctx, http.StatusOK, "ok", users, utils.BuildPaginationMeta(page, limit, total))
	}
}

func (h *AdminHandler) GetUser() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid user id"))
			return
		}
		user, err := h.adminService.GetUser(ctx.Request.Context(), userID)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "ok", user)
	}
}

func (h *AdminHandler) UpdateUserStatus() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		admin, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		userID, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid user id"))
			return
		}
		var req AdminUserStatusRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		user, err := h.adminService.UpdateUserStatus(ctx.Request.Context(), admin.ID, userID, *req.IsActive)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "User status updated", user)
	}
}

func (h *AdminHandler) ListVerificationRequests() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var status *string
		if raw := strings.TrimSpace(ctx.Query("status")); raw != "" {
			lower := strings.ToLower(raw)
			switch models.VerificationStatus(lower) {
			case models.VerificationPending, models.VerificationApproved, models.VerificationRejected:
				status = &lower
			default:
				response.Error(ctx, response.BadRequest("invalid status filter: must be one of pending, approved, rejected"))
				return
			}
		}
		page, limit, offset := utils.ParsePagination(ctx)
		items, total, err := h.adminService.ListVerificationRequests(ctx.Request.Context(), status, limit, offset)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.Paginated(ctx, http.StatusOK, "ok", items, utils.BuildPaginationMeta(page, limit, total))
	}
}

func (h *AdminHandler) GetVerificationRequest() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		requestID, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid verification request id"))
			return
		}
		item, err := h.adminService.GetVerificationRequest(ctx.Request.Context(), requestID)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "ok", item)
	}
}

func (h *AdminHandler) ReviewVerificationRequest() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		admin, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		requestID, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid verification request id"))
			return
		}
		var req AdminVerificationReviewRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		status := models.VerificationStatus(strings.ToLower(string(req.Status)))
		item, err := h.adminService.ReviewVerificationRequest(ctx.Request.Context(), admin.ID, requestID, status, req.AdminNotes)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Verification request reviewed", item)
	}
}

func (h *AdminHandler) ListArtworks() gin.HandlerFunc {
	return func(ctx *gin.Context) {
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
		var artistID *uuid.UUID
		if raw := strings.TrimSpace(ctx.Query("artist_id")); raw != "" {
			parsed, err := uuid.Parse(raw)
			if err != nil {
				response.Error(ctx, response.BadRequest("invalid artist_id"))
				return
			}
			artistID = &parsed
		}
		var search *string
		if raw := strings.TrimSpace(ctx.Query("search")); raw != "" {
			search = &raw
		}
		page, limit, offset := utils.ParsePagination(ctx)
		items, total, err := h.adminService.ListArtworks(ctx.Request.Context(), status, artistID, search, limit, offset)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.Paginated(ctx, http.StatusOK, "ok", items, utils.BuildPaginationMeta(page, limit, total))
	}
}

func (h *AdminHandler) UpdateArtworkStatus() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		admin, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		artworkID, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid artwork id"))
			return
		}
		var req AdminArtworkStatusRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		artwork, err := h.adminService.UpdateArtworkStatus(ctx.Request.Context(), admin.ID, artworkID, models.Status(strings.ToUpper(string(req.Status))), req.Reason)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Artwork status updated", artwork)
	}
}

func (h *AdminHandler) ListAuditLogs() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var adminID *uuid.UUID
		if raw := strings.TrimSpace(ctx.Query("admin_id")); raw != "" {
			parsed, err := uuid.Parse(raw)
			if err != nil {
				response.Error(ctx, response.BadRequest("invalid admin_id"))
				return
			}
			adminID = &parsed
		}
		var entityType *string
		if raw := strings.TrimSpace(ctx.Query("entity_type")); raw != "" {
			entityType = &raw
		}
		page, limit, offset := utils.ParsePagination(ctx)
		items, total, err := h.adminService.ListAuditLogs(ctx.Request.Context(), adminID, entityType, limit, offset)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.Paginated(ctx, http.StatusOK, "ok", items, utils.BuildPaginationMeta(page, limit, total))
	}
}
