package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/models"
	"github.com/kaustubh010/Kala_Hive_Backend/internal/response"
)

// ---------- Favorites ----------

func AddFavorite(ctx context.Context, tx pgx.Tx, userID, artworkID uuid.UUID) error {
	var status string
	err := tx.QueryRow(ctx, `
		SELECT status FROM artworks WHERE id = $1 AND deleted_at IS NULL
	`, artworkID).Scan(&status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return response.NotFound("artwork not found")
		}
		return err
	}
	if status != string(models.StatusPublished) && status != string(models.StatusSold) {
		return response.BadRequest("only published or sold artworks can be favorited")
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO favorites (user_id, artwork_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, artwork_id) DO NOTHING
	`, userID, artworkID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return response.Conflict("artwork is already in favorites")
	}
	_, err = tx.Exec(ctx, `UPDATE artworks SET favorite_count = favorite_count + 1 WHERE id = $1`, artworkID)
	return err
}

func RemoveFavorite(ctx context.Context, tx pgx.Tx, userID, artworkID uuid.UUID) error {
	tag, err := tx.Exec(ctx, `DELETE FROM favorites WHERE user_id = $1 AND artwork_id = $2`, userID, artworkID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return response.NotFound("artwork is not in your favorites")
	}
	_, err = tx.Exec(ctx, `UPDATE artworks SET favorite_count = GREATEST(favorite_count - 1, 0) WHERE id = $1`, artworkID)
	return err
}

func ListFavorites(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, limit, offset int) ([]models.FavoriteItem, int64, error) {
	var total int64
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM favorites f
		INNER JOIN artworks a ON a.id = f.artwork_id
		WHERE f.user_id = $1 AND a.deleted_at IS NULL
	`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := pool.Query(ctx, `
		SELECT
			f.id, f.user_id, f.artwork_id, f.created_at,
			a.id, a.artist_id, a.title, a.slug, a.description, a.price, a.currency, a.medium, a.style,
			a.status, a.is_featured, a.view_count, a.favorite_count, a.created_at, a.updated_at, a.deleted_at,
			u.id, u.name, u.user_name, u.avatar_url, u.location,
			COALESCE(ap.verification_status, 'unverified'), ap.bio, ap.cover_image_url,
			ap.instagram_handle, ap.youtube_handle, ap.website_url,
			COALESCE(ap.portfolio_tags, '{}'), COALESCE(ap.total_sales, 0), ap.average_rating
		FROM favorites f
		INNER JOIN artworks a ON a.id = f.artwork_id
		INNER JOIN users u ON u.id = a.artist_id
		LEFT JOIN artist_profiles ap ON ap.user_id = u.id
		WHERE f.user_id = $1 AND a.deleted_at IS NULL
		ORDER BY f.created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]models.FavoriteItem, 0)
	for rows.Next() {
		var fi models.FavoriteItem
		var artist models.PublicArtistSummary
		if err := rows.Scan(
			&fi.ID, &fi.UserID, &fi.ArtworkID, &fi.CreatedAt,
			&fi.Artwork.ID, &fi.Artwork.ArtistId, &fi.Artwork.Title, &fi.Artwork.Slug, &fi.Artwork.Description,
			&fi.Artwork.Price, &fi.Artwork.Currency, &fi.Artwork.Medium, &fi.Artwork.Style,
			&fi.Artwork.Status, &fi.Artwork.IsFeatured, &fi.Artwork.ViewCount, &fi.Artwork.FavoriteCount,
			&fi.Artwork.CreatedAt, &fi.Artwork.UpdatedAt, &fi.Artwork.DeletedAt,
			&artist.ID, &artist.Name, &artist.UserName, &artist.AvatarURL, &artist.Location,
			&artist.VerificationStatus, &artist.Bio, &artist.CoverImageURL,
			&artist.InstagramHandle, &artist.YoutubeHandle, &artist.WebsiteURL,
			&artist.PortfolioTags, &artist.TotalSales, &artist.AverageRating,
		); err != nil {
			return nil, 0, err
		}
		fi.Artwork.Artist = &artist
		items = append(items, fi)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	for i := range items {
		tags, err := FetchArtworkTags(ctx, pool, items[i].ArtworkID)
		if err != nil {
			return nil, 0, err
		}
		images, err := FetchArtworkImages(ctx, pool, items[i].ArtworkID)
		if err != nil {
			return nil, 0, err
		}
		items[i].Artwork.Tags = tags
		items[i].Artwork.Images = images
	}
	return items, total, nil
}

// ---------- Cart ----------

func EnsureCart(ctx context.Context, q interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}, userID uuid.UUID) (uuid.UUID, time.Time, error) {
	var cartID uuid.UUID
	var updatedAt time.Time
	err := q.QueryRow(ctx, `
		INSERT INTO carts (user_id)
		VALUES ($1)
		ON CONFLICT (user_id) DO UPDATE SET updated_at = carts.updated_at
		RETURNING id, updated_at
	`, userID).Scan(&cartID, &updatedAt)
	return cartID, updatedAt, err
}

func GetCartView(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) (*models.CartView, error) {
	cartID, updatedAt, err := EnsureCart(ctx, pool, userID)
	if err != nil {
		return nil, err
	}

	rows, err := pool.Query(ctx, `
		SELECT
			ci.id, ci.artwork_id, ci.quantity,
			a.title, a.slug, a.price, a.currency, a.status, a.artist_id,
			(SELECT ai.image_url FROM artwork_images ai WHERE ai.artwork_id = a.id ORDER BY ai.is_primary DESC, ai.display_order ASC LIMIT 1) AS primary_image_url,
			(a.deleted_at IS NULL AND a.status = 'PUBLISHED' AND a.price IS NOT NULL) AS is_available
		FROM cart_items ci
		INNER JOIN artworks a ON a.id = ci.artwork_id
		WHERE ci.cart_id = $1
		ORDER BY ci.created_at ASC
	`, cartID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.CartItemView, 0)
	var subtotal int64
	currency := "INR"
	for rows.Next() {
		var item models.CartItemView
		if err := rows.Scan(
			&item.ID, &item.ArtworkID, &item.Quantity,
			&item.Title, &item.Slug, &item.Price, &item.Currency, &item.Status, &item.ArtistID,
			&item.PrimaryImageURL, &item.IsAvailable,
		); err != nil {
			return nil, err
		}
		if item.Currency != "" {
			currency = item.Currency
		}
		if item.IsAvailable && item.Price != nil {
			item.LineTotal = *item.Price * int64(item.Quantity)
			subtotal += item.LineTotal
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &models.CartView{
		ID:        cartID,
		UserID:    userID,
		Items:     items,
		Subtotal:  subtotal,
		Currency:  currency,
		UpdatedAt: updatedAt,
	}, nil
}

func UpsertCartItem(ctx context.Context, tx pgx.Tx, userID, artworkID uuid.UUID, quantity int) error {
	var artistID uuid.UUID
	var status string
	var price *int64
	err := tx.QueryRow(ctx, `
		SELECT artist_id, status, price
		FROM artworks
		WHERE id = $1 AND deleted_at IS NULL
	`, artworkID).Scan(&artistID, &status, &price)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return response.NotFound("artwork not found")
		}
		return err
	}
	if artistID == userID {
		return response.BadRequest("you cannot add your own artwork to the cart")
	}
	if status != string(models.StatusPublished) {
		return response.BadRequest(fmt.Sprintf("artwork is not available for purchase (status: %s)", status))
	}
	if price == nil {
		return response.BadRequest("artwork does not have a price set")
	}

	cartID, _, err := EnsureCart(ctx, tx, userID)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO cart_items (cart_id, artwork_id, quantity)
		VALUES ($1, $2, $3)
		ON CONFLICT (cart_id, artwork_id) DO UPDATE
		SET quantity = EXCLUDED.quantity, updated_at = now()
	`, cartID, artworkID, quantity); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE carts SET updated_at = now() WHERE id = $1`, cartID)
	return err
}

func UpdateCartItemQuantity(ctx context.Context, pool *pgxpool.Pool, userID, artworkID uuid.UUID, quantity int) error {
	tag, err := pool.Exec(ctx, `
		UPDATE cart_items ci
		SET quantity = $3, updated_at = now()
		FROM carts c
		WHERE ci.cart_id = c.id AND c.user_id = $1 AND ci.artwork_id = $2
	`, userID, artworkID, quantity)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return response.NotFound("artwork not found in your cart")
	}
	return nil
}

func RemoveCartItem(ctx context.Context, pool *pgxpool.Pool, userID, artworkID uuid.UUID) error {
	tag, err := pool.Exec(ctx, `
		DELETE FROM cart_items ci
		USING carts c
		WHERE ci.cart_id = c.id AND c.user_id = $1 AND ci.artwork_id = $2
	`, userID, artworkID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return response.NotFound("artwork not found in your cart")
	}
	return nil
}

// ---------- Addresses ----------

func ListAddresses(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID) ([]models.Address, error) {
	rows, err := pool.Query(ctx, `
		SELECT id, user_id, label, full_name, phone, address_line, city, state, pincode, country, is_default, created_at, updated_at
		FROM addresses
		WHERE user_id = $1
		ORDER BY is_default DESC, created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.Address, 0)
	for rows.Next() {
		var a models.Address
		if err := rows.Scan(
			&a.ID, &a.UserID, &a.Label, &a.FullName, &a.Phone, &a.AddressLine,
			&a.City, &a.State, &a.Pincode, &a.Country, &a.IsDefault, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	return items, rows.Err()
}

func GetAddressByID(ctx context.Context, q interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}, userID, addressID uuid.UUID) (*models.Address, error) {
	var a models.Address
	err := q.QueryRow(ctx, `
		SELECT id, user_id, label, full_name, phone, address_line, city, state, pincode, country, is_default, created_at, updated_at
		FROM addresses
		WHERE id = $1 AND user_id = $2
	`, addressID, userID).Scan(
		&a.ID, &a.UserID, &a.Label, &a.FullName, &a.Phone, &a.AddressLine,
		&a.City, &a.State, &a.Pincode, &a.Country, &a.IsDefault, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func CreateAddress(ctx context.Context, tx pgx.Tx, a models.Address) (*models.Address, error) {
	if a.IsDefault {
		if _, err := tx.Exec(ctx, `UPDATE addresses SET is_default = false, updated_at = now() WHERE user_id = $1`, a.UserID); err != nil {
			return nil, err
		}
	}
	var out models.Address
	err := tx.QueryRow(ctx, `
		INSERT INTO addresses (user_id, label, full_name, phone, address_line, city, state, pincode, country, is_default)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, user_id, label, full_name, phone, address_line, city, state, pincode, country, is_default, created_at, updated_at
	`, a.UserID, a.Label, a.FullName, a.Phone, a.AddressLine, a.City, a.State, a.Pincode, a.Country, a.IsDefault).Scan(
		&out.ID, &out.UserID, &out.Label, &out.FullName, &out.Phone, &out.AddressLine,
		&out.City, &out.State, &out.Pincode, &out.Country, &out.IsDefault, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func UpdateAddress(ctx context.Context, tx pgx.Tx, userID, addressID uuid.UUID, label, fullName, phone, addressLine, city, state, pincode, country *string, isDefault *bool) (*models.Address, error) {
	if isDefault != nil && *isDefault {
		if _, err := tx.Exec(ctx, `UPDATE addresses SET is_default = false, updated_at = now() WHERE user_id = $1`, userID); err != nil {
			return nil, err
		}
	}
	var out models.Address
	err := tx.QueryRow(ctx, `
		UPDATE addresses
		SET
			label = COALESCE($3, label),
			full_name = COALESCE($4, full_name),
			phone = COALESCE($5, phone),
			address_line = COALESCE($6, address_line),
			city = COALESCE($7, city),
			state = COALESCE($8, state),
			pincode = COALESCE($9, pincode),
			country = COALESCE($10, country),
			is_default = COALESCE($11, is_default),
			updated_at = now()
		WHERE id = $1 AND user_id = $2
		RETURNING id, user_id, label, full_name, phone, address_line, city, state, pincode, country, is_default, created_at, updated_at
	`, addressID, userID, label, fullName, phone, addressLine, city, state, pincode, country, isDefault).Scan(
		&out.ID, &out.UserID, &out.Label, &out.FullName, &out.Phone, &out.AddressLine,
		&out.City, &out.State, &out.Pincode, &out.Country, &out.IsDefault, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func DeleteAddress(ctx context.Context, pool *pgxpool.Pool, userID, addressID uuid.UUID) (bool, error) {
	tag, err := pool.Exec(ctx, `DELETE FROM addresses WHERE id = $1 AND user_id = $2`, addressID, userID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// ---------- Coupons ----------

func GetCouponByCode(ctx context.Context, q interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}, code string) (*models.Coupon, error) {
	var c models.Coupon
	err := q.QueryRow(ctx, `
		SELECT id, code, discount_type, value, min_order_amount, max_discount_amount, usage_limit, used_count, valid_from, valid_until, is_active, created_at, updated_at
		FROM coupons
		WHERE UPPER(code) = UPPER($1)
	`, code).Scan(
		&c.ID, &c.Code, &c.DiscountType, &c.Value, &c.MinOrderAmount, &c.MaxDiscountAmount,
		&c.UsageLimit, &c.UsedCount, &c.ValidFrom, &c.ValidUntil, &c.IsActive, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func ListCoupons(ctx context.Context, pool *pgxpool.Pool, isActive *bool, limit, offset int) ([]models.Coupon, int64, error) {
	var total int64
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM coupons WHERE ($1::bool IS NULL OR is_active = $1)`, isActive).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := pool.Query(ctx, `
		SELECT id, code, discount_type, value, min_order_amount, max_discount_amount, usage_limit, used_count, valid_from, valid_until, is_active, created_at, updated_at
		FROM coupons
		WHERE ($1::bool IS NULL OR is_active = $1)
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, isActive, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]models.Coupon, 0)
	for rows.Next() {
		var c models.Coupon
		if err := rows.Scan(
			&c.ID, &c.Code, &c.DiscountType, &c.Value, &c.MinOrderAmount, &c.MaxDiscountAmount,
			&c.UsageLimit, &c.UsedCount, &c.ValidFrom, &c.ValidUntil, &c.IsActive, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, c)
	}
	return items, total, rows.Err()
}

func CreateCoupon(ctx context.Context, tx pgx.Tx, c models.Coupon) (*models.Coupon, error) {
	var out models.Coupon
	err := tx.QueryRow(ctx, `
		INSERT INTO coupons (code, discount_type, value, min_order_amount, max_discount_amount, usage_limit, valid_from, valid_until, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, code, discount_type, value, min_order_amount, max_discount_amount, usage_limit, used_count, valid_from, valid_until, is_active, created_at, updated_at
	`, c.Code, c.DiscountType, c.Value, c.MinOrderAmount, c.MaxDiscountAmount, c.UsageLimit, c.ValidFrom, c.ValidUntil, c.IsActive).Scan(
		&out.ID, &out.Code, &out.DiscountType, &out.Value, &out.MinOrderAmount, &out.MaxDiscountAmount,
		&out.UsageLimit, &out.UsedCount, &out.ValidFrom, &out.ValidUntil, &out.IsActive, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func UpdateCoupon(ctx context.Context, tx pgx.Tx, id uuid.UUID, value *int, minOrder, maxDiscount *int64, usageLimit *int, validFrom, validUntil *time.Time, isActive *bool) (*models.Coupon, error) {
	var out models.Coupon
	err := tx.QueryRow(ctx, `
		UPDATE coupons
		SET
			value = COALESCE($2, value),
			min_order_amount = COALESCE($3, min_order_amount),
			max_discount_amount = COALESCE($4, max_discount_amount),
			usage_limit = COALESCE($5, usage_limit),
			valid_from = COALESCE($6, valid_from),
			valid_until = COALESCE($7, valid_until),
			is_active = COALESCE($8, is_active),
			updated_at = now()
		WHERE id = $1
		RETURNING id, code, discount_type, value, min_order_amount, max_discount_amount, usage_limit, used_count, valid_from, valid_until, is_active, created_at, updated_at
	`, id, value, minOrder, maxDiscount, usageLimit, validFrom, validUntil, isActive).Scan(
		&out.ID, &out.Code, &out.DiscountType, &out.Value, &out.MinOrderAmount, &out.MaxDiscountAmount,
		&out.UsageLimit, &out.UsedCount, &out.ValidFrom, &out.ValidUntil, &out.IsActive, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ---------- Orders ----------

func InsertOrderStatusHistory(ctx context.Context, tx pgx.Tx, orderID uuid.UUID, status models.OrderStatus, note *string, changedBy *uuid.UUID) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO order_status_history (order_id, status, note, changed_by)
		VALUES ($1, $2, $3, $4)
	`, orderID, status, note, changedBy)
	return err
}

func FetchOrderItems(ctx context.Context, q interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}, orderID uuid.UUID) ([]models.OrderItem, error) {
	rows, err := q.Query(ctx, `
		SELECT id, order_id, artwork_id, artist_id, artwork_name, price, quantity, created_at
		FROM order_items
		WHERE order_id = $1
		ORDER BY created_at ASC
	`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.OrderItem, 0)
	for rows.Next() {
		var i models.OrderItem
		if err := rows.Scan(&i.ID, &i.OrderID, &i.ArtworkID, &i.ArtistID, &i.ArtworkName, &i.Price, &i.Quantity, &i.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

func FetchOrderStatusHistory(ctx context.Context, q interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}, orderID uuid.UUID) ([]models.OrderStatusHistory, error) {
	rows, err := q.Query(ctx, `
		SELECT id, order_id, status, note, changed_by, created_at
		FROM order_status_history
		WHERE order_id = $1
		ORDER BY created_at ASC
	`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.OrderStatusHistory, 0)
	for rows.Next() {
		var h models.OrderStatusHistory
		if err := rows.Scan(&h.ID, &h.OrderID, &h.Status, &h.Note, &h.ChangedBy, &h.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, h)
	}
	return items, rows.Err()
}

func FetchOrderByID(ctx context.Context, q interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}, orderID uuid.UUID) (*models.Order, error) {
	var o models.Order
	err := q.QueryRow(ctx, `
		SELECT
			id, order_number, user_id, coupon_id, subtotal, shipping_fee, discount_amount, total_amount,
			currency, status, shipping_full_name, shipping_phone, shipping_address_line,
			shipping_city, shipping_state, shipping_pincode, shipping_country, created_at, updated_at
		FROM orders
		WHERE id = $1
	`, orderID).Scan(
		&o.ID, &o.OrderNumber, &o.UserID, &o.CouponID, &o.Subtotal, &o.ShippingFee, &o.DiscountAmount, &o.TotalAmount,
		&o.Currency, &o.Status, &o.ShippingFullName, &o.ShippingPhone, &o.ShippingAddressLine,
		&o.ShippingCity, &o.ShippingState, &o.ShippingPincode, &o.ShippingCountry, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func ListOrdersByBuyer(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, status *string, limit, offset int) ([]models.Order, int64, error) {
	var total int64
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM orders WHERE user_id = $1 AND ($2::text IS NULL OR status = $2)
	`, userID, status).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := pool.Query(ctx, `
		SELECT
			id, order_number, user_id, coupon_id, subtotal, shipping_fee, discount_amount, total_amount,
			currency, status, shipping_full_name, shipping_phone, shipping_address_line,
			shipping_city, shipping_state, shipping_pincode, shipping_country, created_at, updated_at
		FROM orders
		WHERE user_id = $1 AND ($2::text IS NULL OR status = $2)
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4
	`, userID, status, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	return scanOrders(rows, total)
}

func ListOrdersByArtist(ctx context.Context, pool *pgxpool.Pool, artistID uuid.UUID, status *string, limit, offset int) ([]models.Order, int64, error) {
	var total int64
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(DISTINCT o.id)
		FROM orders o
		INNER JOIN order_items oi ON oi.order_id = o.id
		WHERE oi.artist_id = $1 AND ($2::text IS NULL OR o.status = $2)
	`, artistID, status).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := pool.Query(ctx, `
		SELECT DISTINCT
			o.id, o.order_number, o.user_id, o.coupon_id, o.subtotal, o.shipping_fee, o.discount_amount, o.total_amount,
			o.currency, o.status, o.shipping_full_name, o.shipping_phone, o.shipping_address_line,
			o.shipping_city, o.shipping_state, o.shipping_pincode, o.shipping_country, o.created_at, o.updated_at
		FROM orders o
		INNER JOIN order_items oi ON oi.order_id = o.id
		WHERE oi.artist_id = $1 AND ($2::text IS NULL OR o.status = $2)
		ORDER BY o.created_at DESC
		LIMIT $3 OFFSET $4
	`, artistID, status, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	return scanOrders(rows, total)
}

func ListAllOrdersAdmin(ctx context.Context, pool *pgxpool.Pool, status *string, userID *uuid.UUID, search *string, limit, offset int) ([]models.Order, int64, error) {
	var total int64
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM orders
		WHERE ($1::text IS NULL OR status = $1)
		  AND ($2::uuid IS NULL OR user_id = $2)
		  AND ($3::text IS NULL OR order_number ILIKE '%' || $3 || '%')
	`, status, userID, search).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := pool.Query(ctx, `
		SELECT
			id, order_number, user_id, coupon_id, subtotal, shipping_fee, discount_amount, total_amount,
			currency, status, shipping_full_name, shipping_phone, shipping_address_line,
			shipping_city, shipping_state, shipping_pincode, shipping_country, created_at, updated_at
		FROM orders
		WHERE ($1::text IS NULL OR status = $1)
		  AND ($2::uuid IS NULL OR user_id = $2)
		  AND ($3::text IS NULL OR order_number ILIKE '%' || $3 || '%')
		ORDER BY created_at DESC
		LIMIT $4 OFFSET $5
	`, status, userID, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	return scanOrders(rows, total)
}

func scanOrders(rows pgx.Rows, total int64) ([]models.Order, int64, error) {
	items := make([]models.Order, 0)
	for rows.Next() {
		var o models.Order
		if err := rows.Scan(
			&o.ID, &o.OrderNumber, &o.UserID, &o.CouponID, &o.Subtotal, &o.ShippingFee, &o.DiscountAmount, &o.TotalAmount,
			&o.Currency, &o.Status, &o.ShippingFullName, &o.ShippingPhone, &o.ShippingAddressLine,
			&o.ShippingCity, &o.ShippingState, &o.ShippingPincode, &o.ShippingCountry, &o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, o)
	}
	return items, total, rows.Err()
}

func ArtistHasItemInOrder(ctx context.Context, pool *pgxpool.Pool, artistID, orderID uuid.UUID) (bool, error) {
	var exists bool
	err := pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM order_items WHERE order_id = $1 AND artist_id = $2)
	`, orderID, artistID).Scan(&exists)
	return exists, err
}

func RestoreOrderResourcesOnCancel(ctx context.Context, tx pgx.Tx, order *models.Order) error {
	// Restore artworks that were marked SOLD for this order back to PUBLISHED.
	if _, err := tx.Exec(ctx, `
		UPDATE artworks a
		SET status = 'PUBLISHED', updated_at = now()
		FROM order_items oi
		WHERE oi.order_id = $1 AND oi.artwork_id = a.id AND a.status = 'SOLD' AND a.deleted_at IS NULL
	`, order.ID); err != nil {
		return err
	}
	if order.CouponID != nil {
		if _, err := tx.Exec(ctx, `
			UPDATE coupons SET used_count = GREATEST(used_count - 1, 0), updated_at = now()
			WHERE id = $1
		`, *order.CouponID); err != nil {
			return err
		}
	}
	return nil
}
