package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/middleware"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/models"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/response"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/services"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/utils"
)

type CartItemAddRequest struct {
	ArtworkID uuid.UUID `json:"artwork_id" binding:"required"`
	Quantity  int       `json:"quantity" binding:"required"`
}

type CartItemUpdateRequest struct {
	Quantity int `json:"quantity" binding:"required"`
}

type AddressCreateRequest struct {
	Label       *string `json:"label"`
	FullName    string  `json:"full_name" binding:"required"`
	Phone       string  `json:"phone" binding:"required"`
	AddressLine string  `json:"address_line" binding:"required"`
	City        string  `json:"city" binding:"required"`
	State       string  `json:"state" binding:"required"`
	Pincode     string  `json:"pincode" binding:"required"`
	Country     string  `json:"country"`
	IsDefault   bool    `json:"is_default"`
}

type AddressUpdateRequest struct {
	Label       *string `json:"label"`
	FullName    *string `json:"full_name"`
	Phone       *string `json:"phone"`
	AddressLine *string `json:"address_line"`
	City        *string `json:"city"`
	State       *string `json:"state"`
	Pincode     *string `json:"pincode"`
	Country     *string `json:"country"`
	IsDefault   *bool   `json:"is_default"`
}

type CouponValidateRequest struct {
	Code string `json:"code" binding:"required"`
}

type CouponCreateRequest struct {
	Code              string              `json:"code" binding:"required"`
	DiscountType      models.DiscountType `json:"discount_type" binding:"required"`
	Value             int                 `json:"value" binding:"required"`
	MinOrderAmount    *int64              `json:"min_order_amount"`
	MaxDiscountAmount *int64              `json:"max_discount_amount"`
	UsageLimit        *int                `json:"usage_limit"`
	ValidFrom         time.Time           `json:"valid_from" binding:"required"`
	ValidUntil        time.Time           `json:"valid_until" binding:"required"`
	IsActive          *bool               `json:"is_active"`
}

type CouponUpdateRequest struct {
	Value             *int       `json:"value"`
	MinOrderAmount    *int64     `json:"min_order_amount"`
	MaxDiscountAmount *int64     `json:"max_discount_amount"`
	UsageLimit        *int       `json:"usage_limit"`
	ValidFrom         *time.Time `json:"valid_from"`
	ValidUntil        *time.Time `json:"valid_until"`
	IsActive          *bool      `json:"is_active"`
}

type ShippingAddressInline struct {
	FullName    string `json:"full_name"`
	Phone       string `json:"phone"`
	AddressLine string `json:"address_line"`
	City        string `json:"city"`
	State       string `json:"state"`
	Pincode     string `json:"pincode"`
	Country     string `json:"country"`
}

type PlaceOrderRequest struct {
	AddressID  *uuid.UUID             `json:"address_id"`
	Shipping   *ShippingAddressInline `json:"shipping"`
	CouponCode *string                `json:"coupon_code"`
}

type CancelOrderRequest struct {
	Reason *string `json:"reason"`
}

type OrderStatusUpdateRequest struct {
	Status models.OrderStatus `json:"status" binding:"required"`
	Note   *string            `json:"note"`
}

type CommerceHandler struct {
	service *services.CommerceService
}

func NewCommerceHandler(service *services.CommerceService) *CommerceHandler {
	return &CommerceHandler{service: service}
}

func validateOrderStatusQuery(raw string) (*string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	lower := strings.ToLower(strings.TrimSpace(raw))
	switch models.OrderStatus(lower) {
	case models.OrderPlaced, models.OrderPreparing, models.OrderShipped, models.OrderDelivered, models.OrderCompleted, models.OrderCancelled:
		return &lower, nil
	default:
		return nil, response.BadRequest("invalid order status filter: must be placed, preparing, shipped, delivered, completed, or cancelled")
	}
}

// ---------- Buyer Favorites ----------

func (h *CommerceHandler) ListFavorites() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		page, limit, offset := utils.ParsePagination(ctx)
		items, total, err := h.service.ListFavorites(ctx.Request.Context(), subject.ID, limit, offset)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.Paginated(ctx, http.StatusOK, "ok", items, utils.BuildPaginationMeta(page, limit, total))
	}
}

func (h *CommerceHandler) AddFavorite() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		artworkID, err := uuid.Parse(ctx.Param("artwork_id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid artwork_id UUID"))
			return
		}
		if err := h.service.AddFavorite(ctx.Request.Context(), subject.ID, artworkID); err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusCreated, "Added to favorites", nil)
	}
}

func (h *CommerceHandler) RemoveFavorite() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		artworkID, err := uuid.Parse(ctx.Param("artwork_id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid artwork_id UUID"))
			return
		}
		if err := h.service.RemoveFavorite(ctx.Request.Context(), subject.ID, artworkID); err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Removed from favorites", nil)
	}
}

// ---------- Buyer Cart ----------

func (h *CommerceHandler) GetCart() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		cart, err := h.service.GetCart(ctx.Request.Context(), subject.ID)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "ok", cart)
	}
}

func (h *CommerceHandler) AddCartItem() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		var req CartItemAddRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		cart, err := h.service.AddCartItem(ctx.Request.Context(), subject.ID, req.ArtworkID, req.Quantity)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Cart updated", cart)
	}
}

func (h *CommerceHandler) UpdateCartItem() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		artworkID, err := uuid.Parse(ctx.Param("artwork_id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid artwork_id UUID"))
			return
		}
		var req CartItemUpdateRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		cart, err := h.service.UpdateCartItem(ctx.Request.Context(), subject.ID, artworkID, req.Quantity)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Cart item updated", cart)
	}
}

func (h *CommerceHandler) RemoveCartItem() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		artworkID, err := uuid.Parse(ctx.Param("artwork_id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid artwork_id UUID"))
			return
		}
		cart, err := h.service.RemoveCartItem(ctx.Request.Context(), subject.ID, artworkID)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Item removed from cart", cart)
	}
}

// ---------- Buyer Addresses ----------

func (h *CommerceHandler) ListAddresses() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		items, err := h.service.ListAddresses(ctx.Request.Context(), subject.ID)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "ok", items)
	}
}

func (h *CommerceHandler) CreateAddress() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		var req AddressCreateRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		addr, err := h.service.CreateAddress(ctx.Request.Context(), models.Address{
			UserID:      subject.ID,
			Label:       req.Label,
			FullName:    req.FullName,
			Phone:       req.Phone,
			AddressLine: req.AddressLine,
			City:        req.City,
			State:       req.State,
			Pincode:     req.Pincode,
			Country:     req.Country,
			IsDefault:   req.IsDefault,
		})
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusCreated, "Address saved", addr)
	}
}

func (h *CommerceHandler) UpdateAddress() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		id, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid address id UUID"))
			return
		}
		var req AddressUpdateRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		addr, err := h.service.UpdateAddress(ctx.Request.Context(), subject.ID, id, req.Label, req.FullName, req.Phone, req.AddressLine, req.City, req.State, req.Pincode, req.Country, req.IsDefault)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Address updated", addr)
	}
}

func (h *CommerceHandler) DeleteAddress() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		id, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid address id UUID"))
			return
		}
		if err := h.service.DeleteAddress(ctx.Request.Context(), subject.ID, id); err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Address deleted", nil)
	}
}

// ---------- Buyer Coupons & Orders ----------

func (h *CommerceHandler) ValidateCoupon() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		var req CouponValidateRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		res, err := h.service.ValidateCouponForUser(ctx.Request.Context(), subject.ID, req.Code)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Coupon is valid", res)
	}
}

func (h *CommerceHandler) PlaceOrder() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		var req PlaceOrderRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		var inline *services.ShippingSnapshot
		if req.Shipping != nil {
			inline = &services.ShippingSnapshot{
				FullName:    req.Shipping.FullName,
				Phone:       req.Shipping.Phone,
				AddressLine: req.Shipping.AddressLine,
				City:        req.Shipping.City,
				State:       req.Shipping.State,
				Pincode:     req.Shipping.Pincode,
				Country:     req.Shipping.Country,
			}
		}
		order, err := h.service.PlaceOrder(ctx.Request.Context(), subject.ID, req.AddressID, inline, req.CouponCode)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusCreated, "Order placed successfully", order)
	}
}

func (h *CommerceHandler) ListBuyerOrders() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		status, err := validateOrderStatusQuery(ctx.Query("status"))
		if err != nil {
			response.Error(ctx, err)
			return
		}
		page, limit, offset := utils.ParsePagination(ctx)
		items, total, err := h.service.ListBuyerOrders(ctx.Request.Context(), subject.ID, status, limit, offset)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.Paginated(ctx, http.StatusOK, "ok", items, utils.BuildPaginationMeta(page, limit, total))
	}
}

func (h *CommerceHandler) GetBuyerOrder() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		id, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid order id UUID"))
			return
		}
		detail, err := h.service.GetBuyerOrderDetail(ctx.Request.Context(), subject.ID, id)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "ok", detail)
	}
}

func (h *CommerceHandler) CancelBuyerOrder() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		id, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid order id UUID"))
			return
		}
		var req CancelOrderRequest
		if ctx.Request.ContentLength > 0 {
			if err := ctx.ShouldBindJSON(&req); err != nil {
				response.Error(ctx, response.BadRequest(err.Error()))
				return
			}
		}
		detail, err := h.service.CancelBuyerOrder(ctx.Request.Context(), subject.ID, id, req.Reason)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Order cancelled", detail)
	}
}

// ---------- Artist Orders ----------

func (h *CommerceHandler) ListArtistOrders() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		status, err := validateOrderStatusQuery(ctx.Query("status"))
		if err != nil {
			response.Error(ctx, err)
			return
		}
		page, limit, offset := utils.ParsePagination(ctx)
		items, total, err := h.service.ListArtistOrders(ctx.Request.Context(), subject.ID, status, limit, offset)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.Paginated(ctx, http.StatusOK, "ok", items, utils.BuildPaginationMeta(page, limit, total))
	}
}

func (h *CommerceHandler) GetArtistOrder() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		id, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid order id UUID"))
			return
		}
		detail, err := h.service.GetArtistOrderDetail(ctx.Request.Context(), subject.ID, id)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "ok", detail)
	}
}

func (h *CommerceHandler) UpdateArtistOrderStatus() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		subject, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		id, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid order id UUID"))
			return
		}
		var req OrderStatusUpdateRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		detail, err := h.service.UpdateArtistOrderStatus(ctx.Request.Context(), subject.ID, id, models.OrderStatus(strings.ToLower(string(req.Status))), req.Note)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Order status updated", detail)
	}
}

// ---------- Admin Coupons & Orders ----------

func (h *CommerceHandler) ListCouponsAdmin() gin.HandlerFunc {
	return func(ctx *gin.Context) {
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
		items, total, err := h.service.ListCouponsAdmin(ctx.Request.Context(), isActive, limit, offset)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.Paginated(ctx, http.StatusOK, "ok", items, utils.BuildPaginationMeta(page, limit, total))
	}
}

func (h *CommerceHandler) CreateCouponAdmin() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		admin, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		var req CouponCreateRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		active := true
		if req.IsActive != nil {
			active = *req.IsActive
		}
		c, err := h.service.CreateCouponAdmin(ctx.Request.Context(), admin.ID, models.Coupon{
			Code:              req.Code,
			DiscountType:      models.DiscountType(strings.ToLower(string(req.DiscountType))),
			Value:             req.Value,
			MinOrderAmount:    req.MinOrderAmount,
			MaxDiscountAmount: req.MaxDiscountAmount,
			UsageLimit:        req.UsageLimit,
			ValidFrom:         req.ValidFrom,
			ValidUntil:        req.ValidUntil,
			IsActive:          active,
		})
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusCreated, "Coupon created", c)
	}
}

func (h *CommerceHandler) UpdateCouponAdmin() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		admin, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		id, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid coupon id UUID"))
			return
		}
		var req CouponUpdateRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		c, err := h.service.UpdateCouponAdmin(ctx.Request.Context(), admin.ID, id, req.Value, req.MinOrderAmount, req.MaxDiscountAmount, req.UsageLimit, req.ValidFrom, req.ValidUntil, req.IsActive)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Coupon updated", c)
	}
}

func (h *CommerceHandler) ListOrdersAdmin() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		status, err := validateOrderStatusQuery(ctx.Query("status"))
		if err != nil {
			response.Error(ctx, err)
			return
		}
		var userID *uuid.UUID
		if raw := strings.TrimSpace(ctx.Query("user_id")); raw != "" {
			parsed, err := uuid.Parse(raw)
			if err != nil {
				response.Error(ctx, response.BadRequest("invalid user_id UUID"))
				return
			}
			userID = &parsed
		}
		var search *string
		if raw := strings.TrimSpace(ctx.Query("search")); raw != "" {
			search = &raw
		}
		page, limit, offset := utils.ParsePagination(ctx)
		items, total, err := h.service.ListAllOrdersAdmin(ctx.Request.Context(), status, userID, search, limit, offset)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.Paginated(ctx, http.StatusOK, "ok", items, utils.BuildPaginationMeta(page, limit, total))
	}
}

func (h *CommerceHandler) UpdateOrderStatusAdmin() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		admin, ok := middleware.CurrentSubject(ctx)
		if !ok {
			response.Error(ctx, response.Unauthorized("authentication required"))
			return
		}
		id, err := uuid.Parse(ctx.Param("id"))
		if err != nil {
			response.Error(ctx, response.BadRequest("invalid order id UUID"))
			return
		}
		var req OrderStatusUpdateRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			response.Error(ctx, response.BadRequest(err.Error()))
			return
		}
		detail, err := h.service.UpdateOrderStatusAdmin(ctx.Request.Context(), admin.ID, id, models.OrderStatus(strings.ToLower(string(req.Status))), req.Note)
		if err != nil {
			response.Error(ctx, err)
			return
		}
		response.JSON(ctx, http.StatusOK, "Order status updated", detail)
	}
}
