package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/models"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/repository"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/response"
)

type CommerceService struct {
	pool *pgxpool.Pool
}

func NewCommerceService(pool *pgxpool.Pool) *CommerceService {
	return &CommerceService{pool: pool}
}

// ---------- Favorites ----------

func (s *CommerceService) AddFavorite(ctx context.Context, userID, artworkID uuid.UUID) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := repository.AddFavorite(ctx, tx, userID, artworkID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *CommerceService) RemoveFavorite(ctx context.Context, userID, artworkID uuid.UUID) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := repository.RemoveFavorite(ctx, tx, userID, artworkID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *CommerceService) ListFavorites(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.FavoriteItem, int64, error) {
	return repository.ListFavorites(ctx, s.pool, userID, limit, offset)
}

// ---------- Cart ----------

func (s *CommerceService) GetCart(ctx context.Context, userID uuid.UUID) (*models.CartView, error) {
	return repository.GetCartView(ctx, s.pool, userID)
}

func (s *CommerceService) AddCartItem(ctx context.Context, userID, artworkID uuid.UUID, quantity int) (*models.CartView, error) {
	if quantity <= 0 {
		return nil, response.BadRequest("quantity must be greater than 0")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if err := repository.UpsertCartItem(ctx, tx, userID, artworkID, quantity); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return repository.GetCartView(ctx, s.pool, userID)
}

func (s *CommerceService) UpdateCartItem(ctx context.Context, userID, artworkID uuid.UUID, quantity int) (*models.CartView, error) {
	if quantity <= 0 {
		return nil, response.BadRequest("quantity must be greater than 0")
	}
	if err := repository.UpdateCartItemQuantity(ctx, s.pool, userID, artworkID, quantity); err != nil {
		return nil, err
	}
	return repository.GetCartView(ctx, s.pool, userID)
}

func (s *CommerceService) RemoveCartItem(ctx context.Context, userID, artworkID uuid.UUID) (*models.CartView, error) {
	if err := repository.RemoveCartItem(ctx, s.pool, userID, artworkID); err != nil {
		return nil, err
	}
	return repository.GetCartView(ctx, s.pool, userID)
}

// ---------- Addresses ----------

func (s *CommerceService) ListAddresses(ctx context.Context, userID uuid.UUID) ([]models.Address, error) {
	return repository.ListAddresses(ctx, s.pool, userID)
}

func (s *CommerceService) CreateAddress(ctx context.Context, a models.Address) (*models.Address, error) {
	a.FullName = strings.TrimSpace(a.FullName)
	a.Phone = strings.TrimSpace(a.Phone)
	a.AddressLine = strings.TrimSpace(a.AddressLine)
	a.City = strings.TrimSpace(a.City)
	a.State = strings.TrimSpace(a.State)
	a.Pincode = strings.TrimSpace(a.Pincode)
	a.Country = strings.TrimSpace(a.Country)
	if a.Country == "" {
		a.Country = "India"
	}
	if a.FullName == "" || a.Phone == "" || a.AddressLine == "" || a.City == "" || a.State == "" || a.Pincode == "" {
		return nil, response.BadRequest("full_name, phone, address_line, city, state, and pincode are required")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	out, err := repository.CreateAddress(ctx, tx, a)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *CommerceService) UpdateAddress(ctx context.Context, userID, addressID uuid.UUID, label, fullName, phone, addressLine, city, state, pincode, country *string, isDefault *bool) (*models.Address, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	out, err := repository.UpdateAddress(ctx, tx, userID, addressID, label, fullName, phone, addressLine, city, state, pincode, country, isDefault)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("address not found")
		}
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *CommerceService) DeleteAddress(ctx context.Context, userID, addressID uuid.UUID) error {
	deleted, err := repository.DeleteAddress(ctx, s.pool, userID, addressID)
	if err != nil {
		return err
	}
	if !deleted {
		return response.NotFound("address not found")
	}
	return nil
}

// ---------- Coupons ----------

func computeCouponDiscount(c *models.Coupon, subtotal int64) (int64, error) {
	now := time.Now()
	if !c.IsActive {
		return 0, response.BadRequest("coupon is inactive")
	}
	if now.Before(c.ValidFrom) {
		return 0, response.BadRequest(fmt.Sprintf("coupon is not valid yet (starts at %s)", c.ValidFrom.Format(time.RFC3339)))
	}
	if now.After(c.ValidUntil) {
		return 0, response.BadRequest(fmt.Sprintf("coupon expired at %s", c.ValidUntil.Format(time.RFC3339)))
	}
	if c.UsageLimit != nil && c.UsedCount >= *c.UsageLimit {
		return 0, response.BadRequest("coupon usage limit has been reached")
	}
	if c.MinOrderAmount != nil && subtotal < *c.MinOrderAmount {
		return 0, response.BadRequest(fmt.Sprintf("minimum order amount for coupon '%s' is %d paise", c.Code, *c.MinOrderAmount))
	}

	var discount int64
	if c.DiscountType == models.DiscountFlat {
		discount = int64(c.Value)
	} else {
		discount = (subtotal * int64(c.Value)) / 100
		if c.MaxDiscountAmount != nil && discount > *c.MaxDiscountAmount {
			discount = *c.MaxDiscountAmount
		}
	}
	if discount > subtotal {
		discount = subtotal
	}
	if discount < 0 {
		discount = 0
	}
	return discount, nil
}

func (s *CommerceService) ValidateCouponForUser(ctx context.Context, userID uuid.UUID, code string) (*models.CouponValidationResult, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return nil, response.BadRequest("coupon code is required")
	}
	cart, err := repository.GetCartView(ctx, s.pool, userID)
	if err != nil {
		return nil, err
	}
	if len(cart.Items) == 0 {
		return nil, response.BadRequest("cart is empty")
	}
	if cart.Subtotal <= 0 {
		return nil, response.BadRequest("no purchasable items in cart")
	}

	coupon, err := repository.GetCouponByCode(ctx, s.pool, code)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound(fmt.Sprintf("coupon '%s' not found", code))
		}
		return nil, err
	}
	discount, err := computeCouponDiscount(coupon, cart.Subtotal)
	if err != nil {
		return nil, err
	}
	return &models.CouponValidationResult{
		Code:           coupon.Code,
		DiscountType:   coupon.DiscountType,
		Value:          coupon.Value,
		Subtotal:       cart.Subtotal,
		DiscountAmount: discount,
		FinalAmount:    cart.Subtotal - discount,
		Currency:       cart.Currency,
	}, nil
}

func (s *CommerceService) ListCouponsAdmin(ctx context.Context, isActive *bool, limit, offset int) ([]models.Coupon, int64, error) {
	return repository.ListCoupons(ctx, s.pool, isActive, limit, offset)
}

func (s *CommerceService) CreateCouponAdmin(ctx context.Context, adminID uuid.UUID, c models.Coupon) (*models.Coupon, error) {
	c.Code = strings.ToUpper(strings.TrimSpace(c.Code))
	if c.Code == "" {
		return nil, response.BadRequest("coupon code is required")
	}
	if c.DiscountType != models.DiscountFlat && c.DiscountType != models.DiscountPercentage {
		return nil, response.BadRequest("discount_type must be 'flat' or 'percentage'")
	}
	if c.Value <= 0 {
		return nil, response.BadRequest("coupon value must be greater than 0")
	}
	if c.DiscountType == models.DiscountPercentage && c.Value > 100 {
		return nil, response.BadRequest("percentage coupon value cannot exceed 100")
	}
	if !c.ValidUntil.After(c.ValidFrom) {
		return nil, response.BadRequest("valid_until must be after valid_from")
	}
	if c.MinOrderAmount != nil && *c.MinOrderAmount < 0 {
		return nil, response.BadRequest("min_order_amount cannot be negative")
	}
	if c.MaxDiscountAmount != nil && *c.MaxDiscountAmount < 0 {
		return nil, response.BadRequest("max_discount_amount cannot be negative")
	}
	if c.UsageLimit != nil && *c.UsageLimit < 0 {
		return nil, response.BadRequest("usage_limit cannot be negative")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	out, err := repository.CreateCoupon(ctx, tx, c)
	if err != nil {
		return nil, err
	}
	if err := repository.LogAdminAction(ctx, tx, adminID, "coupon_created", "coupon", out.ID, map[string]any{
		"code":          out.Code,
		"discount_type": out.DiscountType,
		"value":         out.Value,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *CommerceService) UpdateCouponAdmin(ctx context.Context, adminID, couponID uuid.UUID, value *int, minOrder, maxDiscount *int64, usageLimit *int, validFrom, validUntil *time.Time, isActive *bool) (*models.Coupon, error) {
	if value != nil && *value <= 0 {
		return nil, response.BadRequest("coupon value must be greater than 0")
	}
	if validFrom != nil && validUntil != nil && !validUntil.After(*validFrom) {
		return nil, response.BadRequest("valid_until must be after valid_from")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	out, err := repository.UpdateCoupon(ctx, tx, couponID, value, minOrder, maxDiscount, usageLimit, validFrom, validUntil, isActive)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("coupon not found")
		}
		return nil, err
	}
	if err := repository.LogAdminAction(ctx, tx, adminID, "coupon_updated", "coupon", out.ID, map[string]any{
		"code":      out.Code,
		"is_active": out.IsActive,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return out, nil
}

// ---------- Orders ----------

type ShippingSnapshot struct {
	FullName    string
	Phone       string
	AddressLine string
	City        string
	State       string
	Pincode     string
	Country     string
}

func generateOrderNumber() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return fmt.Sprintf("ORD-%s-%s", time.Now().UTC().Format("20060102"), strings.ToUpper(hex.EncodeToString(b)))
}

func (s *CommerceService) PlaceOrder(ctx context.Context, userID uuid.UUID, addressID *uuid.UUID, inline *ShippingSnapshot, couponCode *string) (*models.OrderDetail, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// 1. Resolve shipping snapshot
	var ship ShippingSnapshot
	if addressID != nil {
		addr, err := repository.GetAddressByID(ctx, tx, userID, *addressID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, response.NotFound("shipping address not found")
			}
			return nil, err
		}
		ship = ShippingSnapshot{
			FullName:    addr.FullName,
			Phone:       addr.Phone,
			AddressLine: addr.AddressLine,
			City:        addr.City,
			State:       addr.State,
			Pincode:     addr.Pincode,
			Country:     addr.Country,
		}
	} else if inline != nil {
		ship = ShippingSnapshot{
			FullName:    strings.TrimSpace(inline.FullName),
			Phone:       strings.TrimSpace(inline.Phone),
			AddressLine: strings.TrimSpace(inline.AddressLine),
			City:        strings.TrimSpace(inline.City),
			State:       strings.TrimSpace(inline.State),
			Pincode:     strings.TrimSpace(inline.Pincode),
			Country:     strings.TrimSpace(inline.Country),
		}
		if ship.Country == "" {
			ship.Country = "India"
		}
		if ship.FullName == "" || ship.Phone == "" || ship.AddressLine == "" || ship.City == "" || ship.State == "" || ship.Pincode == "" {
			return nil, response.BadRequest("provide either address_id or all shipping fields (full_name, phone, address_line, city, state, pincode)")
		}
	} else {
		return nil, response.BadRequest("shipping address_id or shipping details are required")
	}

	// 2. Load cart items and lock artworks
	var cartID uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT id FROM carts WHERE user_id = $1`, userID).Scan(&cartID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.BadRequest("your cart is empty")
		}
		return nil, err
	}

	rows, err := tx.Query(ctx, `
		SELECT ci.artwork_id, ci.quantity, a.artist_id, a.title, a.price, a.currency, a.status, a.deleted_at
		FROM cart_items ci
		INNER JOIN artworks a ON a.id = ci.artwork_id
		WHERE ci.cart_id = $1
		FOR UPDATE OF a
	`, cartID)
	if err != nil {
		return nil, err
	}

	type pendingItem struct {
		artworkID uuid.UUID
		artistID  uuid.UUID
		title     string
		price     int64
		currency  string
		quantity  int
	}
	items := make([]pendingItem, 0)
	var subtotal int64
	currency := "INR"

	for rows.Next() {
		var artID, artistID uuid.UUID
		var title, cur, status string
		var price *int64
		var qty int
		var deletedAt *time.Time
		if err := rows.Scan(&artID, &qty, &artistID, &title, &price, &cur, &status, &deletedAt); err != nil {
			rows.Close()
			return nil, err
		}
		if deletedAt != nil {
			rows.Close()
			return nil, response.BadRequest(fmt.Sprintf("artwork '%s' is no longer available", title))
		}
		if status != string(models.StatusPublished) {
			rows.Close()
			return nil, response.Conflict(fmt.Sprintf("artwork '%s' is no longer available for purchase (status: %s)", title, status))
		}
		if price == nil {
			rows.Close()
			return nil, response.BadRequest(fmt.Sprintf("artwork '%s' does not have a valid price", title))
		}
		if artistID == userID {
			rows.Close()
			return nil, response.BadRequest(fmt.Sprintf("you cannot purchase your own artwork '%s'", title))
		}
		if cur != "" {
			currency = cur
		}
		subtotal += *price * int64(qty)
		items = append(items, pendingItem{
			artworkID: artID,
			artistID:  artistID,
			title:     title,
			price:     *price,
			currency:  cur,
			quantity:  qty,
		})
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	if len(items) == 0 {
		return nil, response.BadRequest("your cart is empty")
	}

	// 3. Apply optional coupon atomically
	var couponID *uuid.UUID
	var discountAmount int64
	if couponCode != nil && strings.TrimSpace(*couponCode) != "" {
		code := strings.ToUpper(strings.TrimSpace(*couponCode))
		coupon, err := repository.GetCouponByCode(ctx, tx, code)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, response.NotFound(fmt.Sprintf("coupon '%s' not found", code))
			}
			return nil, err
		}
		discount, err := computeCouponDiscount(coupon, subtotal)
		if err != nil {
			return nil, err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE coupons
			SET used_count = used_count + 1, updated_at = now()
			WHERE id = $1 AND (usage_limit IS NULL OR used_count < usage_limit)
		`, coupon.ID)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			return nil, response.BadRequest("coupon usage limit has been reached")
		}
		couponID = &coupon.ID
		discountAmount = discount
	}

	shippingFee := int64(0) // Calculated via Shiprocket in Phase 4
	totalAmount := subtotal + shippingFee - discountAmount
	if totalAmount < 0 {
		totalAmount = 0
	}

	// 4. Create order
	var order models.Order
	orderNumber := generateOrderNumber()
	if err := tx.QueryRow(ctx, `
		INSERT INTO orders (
			order_number, user_id, coupon_id, subtotal, shipping_fee, discount_amount, total_amount,
			currency, status, shipping_full_name, shipping_phone, shipping_address_line,
			shipping_city, shipping_state, shipping_pincode, shipping_country
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'placed',$9,$10,$11,$12,$13,$14,$15)
		RETURNING
			id, order_number, user_id, coupon_id, subtotal, shipping_fee, discount_amount, total_amount,
			currency, status, shipping_full_name, shipping_phone, shipping_address_line,
			shipping_city, shipping_state, shipping_pincode, shipping_country, created_at, updated_at
	`, orderNumber, userID, couponID, subtotal, shippingFee, discountAmount, totalAmount,
		currency, ship.FullName, ship.Phone, ship.AddressLine, ship.City, ship.State, ship.Pincode, ship.Country,
	).Scan(
		&order.ID, &order.OrderNumber, &order.UserID, &order.CouponID, &order.Subtotal, &order.ShippingFee,
		&order.DiscountAmount, &order.TotalAmount, &order.Currency, &order.Status,
		&order.ShippingFullName, &order.ShippingPhone, &order.ShippingAddressLine,
		&order.ShippingCity, &order.ShippingState, &order.ShippingPincode, &order.ShippingCountry,
		&order.CreatedAt, &order.UpdatedAt,
	); err != nil {
		return nil, err
	}

	// 5. Insert order_items and mark artworks SOLD atomically
	orderItems := make([]models.OrderItem, 0, len(items))
	for _, item := range items {
		tag, err := tx.Exec(ctx, `
			UPDATE artworks SET status = 'SOLD', updated_at = now()
			WHERE id = $1 AND status = 'PUBLISHED' AND deleted_at IS NULL
		`, item.artworkID)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			return nil, response.Conflict(fmt.Sprintf("artwork '%s' was just purchased by another buyer", item.title))
		}
		var oi models.OrderItem
		if err := tx.QueryRow(ctx, `
			INSERT INTO order_items (order_id, artwork_id, artist_id, artwork_name, price, quantity)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id, order_id, artwork_id, artist_id, artwork_name, price, quantity, created_at
		`, order.ID, item.artworkID, item.artistID, item.title, item.price, item.quantity).Scan(
			&oi.ID, &oi.OrderID, &oi.ArtworkID, &oi.ArtistID, &oi.ArtworkName, &oi.Price, &oi.Quantity, &oi.CreatedAt,
		); err != nil {
			return nil, err
		}
		orderItems = append(orderItems, oi)
	}

	note := "Order placed by buyer"
	if err := repository.InsertOrderStatusHistory(ctx, tx, order.ID, models.OrderPlaced, &note, &userID); err != nil {
		return nil, err
	}

	// 6. Clear cart
	if _, err := tx.Exec(ctx, `DELETE FROM cart_items WHERE cart_id = $1`, cartID); err != nil {
		return nil, err
	}

	history, err := repository.FetchOrderStatusHistory(ctx, tx, order.ID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &models.OrderDetail{
		Order:         order,
		Items:         orderItems,
		StatusHistory: history,
	}, nil
}

func (s *CommerceService) ListBuyerOrders(ctx context.Context, userID uuid.UUID, status *string, limit, offset int) ([]models.Order, int64, error) {
	return repository.ListOrdersByBuyer(ctx, s.pool, userID, status, limit, offset)
}

func (s *CommerceService) GetBuyerOrderDetail(ctx context.Context, userID, orderID uuid.UUID) (*models.OrderDetail, error) {
	order, err := repository.FetchOrderByID(ctx, s.pool, orderID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("order not found")
		}
		return nil, err
	}
	if order.UserID != userID {
		return nil, response.Forbidden("this order does not belong to you")
	}
	return s.hydrateOrderDetail(ctx, order)
}

func (s *CommerceService) CancelBuyerOrder(ctx context.Context, userID, orderID uuid.UUID, reason *string) (*models.OrderDetail, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	order, err := repository.FetchOrderByID(ctx, tx, orderID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("order not found")
		}
		return nil, err
	}
	if order.UserID != userID {
		return nil, response.Forbidden("this order does not belong to you")
	}
	if order.Status != models.OrderPlaced && order.Status != models.OrderPreparing {
		return nil, response.BadRequest(fmt.Sprintf("order cannot be cancelled while in '%s' status", order.Status))
	}

	if _, err := tx.Exec(ctx, `UPDATE orders SET status = 'cancelled', updated_at = now() WHERE id = $1`, orderID); err != nil {
		return nil, err
	}
	if err := repository.RestoreOrderResourcesOnCancel(ctx, tx, order); err != nil {
		return nil, err
	}
	note := "Cancelled by buyer"
	if reason != nil && strings.TrimSpace(*reason) != "" {
		note = "Cancelled by buyer: " + strings.TrimSpace(*reason)
	}
	if err := repository.InsertOrderStatusHistory(ctx, tx, orderID, models.OrderCancelled, &note, &userID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetBuyerOrderDetail(ctx, userID, orderID)
}

func (s *CommerceService) ListArtistOrders(ctx context.Context, artistID uuid.UUID, status *string, limit, offset int) ([]models.Order, int64, error) {
	return repository.ListOrdersByArtist(ctx, s.pool, artistID, status, limit, offset)
}

func (s *CommerceService) GetArtistOrderDetail(ctx context.Context, artistID, orderID uuid.UUID) (*models.OrderDetail, error) {
	has, err := repository.ArtistHasItemInOrder(ctx, s.pool, artistID, orderID)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, response.NotFound("order not found for this artist")
	}
	order, err := repository.FetchOrderByID(ctx, s.pool, orderID)
	if err != nil {
		return nil, err
	}
	return s.hydrateOrderDetail(ctx, order)
}

func (s *CommerceService) UpdateArtistOrderStatus(ctx context.Context, artistID, orderID uuid.UUID, targetStatus models.OrderStatus, note *string) (*models.OrderDetail, error) {
	if targetStatus != models.OrderPreparing {
		return nil, response.BadRequest("artists can only transition orders to 'preparing'")
	}
	has, err := repository.ArtistHasItemInOrder(ctx, s.pool, artistID, orderID)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, response.NotFound("order not found for this artist")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	order, err := repository.FetchOrderByID(ctx, tx, orderID)
	if err != nil {
		return nil, err
	}
	if order.Status != models.OrderPlaced {
		return nil, response.BadRequest(fmt.Sprintf("order must be in 'placed' status to mark as 'preparing' (current: '%s')", order.Status))
	}
	if _, err := tx.Exec(ctx, `UPDATE orders SET status = 'preparing', updated_at = now() WHERE id = $1`, orderID); err != nil {
		return nil, err
	}
	msg := "Artist started preparing order"
	if note != nil && strings.TrimSpace(*note) != "" {
		msg = strings.TrimSpace(*note)
	}
	if err := repository.InsertOrderStatusHistory(ctx, tx, orderID, models.OrderPreparing, &msg, &artistID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetArtistOrderDetail(ctx, artistID, orderID)
}

func (s *CommerceService) ListAllOrdersAdmin(ctx context.Context, status *string, userID *uuid.UUID, search *string, limit, offset int) ([]models.Order, int64, error) {
	return repository.ListAllOrdersAdmin(ctx, s.pool, status, userID, search, limit, offset)
}

func (s *CommerceService) UpdateOrderStatusAdmin(ctx context.Context, adminID, orderID uuid.UUID, targetStatus models.OrderStatus, note *string) (*models.OrderDetail, error) {
	switch targetStatus {
	case models.OrderPlaced, models.OrderPreparing, models.OrderShipped, models.OrderDelivered, models.OrderCompleted, models.OrderCancelled:
	default:
		return nil, response.BadRequest(fmt.Sprintf("invalid order status '%s'", targetStatus))
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	order, err := repository.FetchOrderByID(ctx, tx, orderID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("order not found")
		}
		return nil, err
	}
	if order.Status == targetStatus {
		return nil, response.BadRequest(fmt.Sprintf("order is already in '%s' status", targetStatus))
	}
	if order.Status == models.OrderCancelled {
		return nil, response.BadRequest("cannot change status of a cancelled order")
	}

	if _, err := tx.Exec(ctx, `UPDATE orders SET status = $2, updated_at = now() WHERE id = $1`, orderID, targetStatus); err != nil {
		return nil, err
	}
	if targetStatus == models.OrderCancelled {
		if err := repository.RestoreOrderResourcesOnCancel(ctx, tx, order); err != nil {
			return nil, err
		}
	}
	if targetStatus == models.OrderCompleted {
		// Increment artist_profiles.total_sales for each distinct item quantity.
		if _, err := tx.Exec(ctx, `
			UPDATE artist_profiles ap
			SET total_sales = ap.total_sales + sub.qty, updated_at = now()
			FROM (
				SELECT artist_id, SUM(quantity)::int AS qty
				FROM order_items WHERE order_id = $1 GROUP BY artist_id
			) sub
			WHERE ap.user_id = sub.artist_id
		`, orderID); err != nil {
			return nil, err
		}
	}
	msg := fmt.Sprintf("Order status updated to '%s' by admin", targetStatus)
	if note != nil && strings.TrimSpace(*note) != "" {
		msg = strings.TrimSpace(*note)
	}
	if err := repository.InsertOrderStatusHistory(ctx, tx, orderID, targetStatus, &msg, &adminID); err != nil {
		return nil, err
	}
	if err := repository.LogAdminAction(ctx, tx, adminID, "order_status_changed", "order", orderID, map[string]any{
		"from_status": order.Status,
		"to_status":   targetStatus,
		"note":        msg,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	updated, err := repository.FetchOrderByID(ctx, s.pool, orderID)
	if err != nil {
		return nil, err
	}
	return s.hydrateOrderDetail(ctx, updated)
}

func (s *CommerceService) hydrateOrderDetail(ctx context.Context, order *models.Order) (*models.OrderDetail, error) {
	items, err := repository.FetchOrderItems(ctx, s.pool, order.ID)
	if err != nil {
		return nil, err
	}
	history, err := repository.FetchOrderStatusHistory(ctx, s.pool, order.ID)
	if err != nil {
		return nil, err
	}
	return &models.OrderDetail{
		Order:         *order,
		Items:         items,
		StatusHistory: history,
	}, nil
}
