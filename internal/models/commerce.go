package models

import (
	"time"

	"github.com/google/uuid"
)

type FavoriteItem struct {
	ID        uuid.UUID     `json:"id"`
	UserID    uuid.UUID     `json:"user_id"`
	ArtworkID uuid.UUID     `json:"artwork_id"`
	CreatedAt time.Time     `json:"created_at"`
	Artwork   PublicArtwork `json:"artwork"`
}

type CartItemView struct {
	ID              uuid.UUID `json:"id"`
	ArtworkID       uuid.UUID `json:"artwork_id"`
	Quantity        int       `json:"quantity"`
	Title           string    `json:"title"`
	Slug            string    `json:"slug"`
	Price           *int64    `json:"price"`
	Currency        string    `json:"currency"`
	Status          Status    `json:"status"`
	ArtistID        uuid.UUID `json:"artist_id"`
	PrimaryImageURL *string   `json:"primary_image_url,omitempty"`
	IsAvailable     bool      `json:"is_available"`
	LineTotal       int64     `json:"line_total"`
}

type CartView struct {
	ID        uuid.UUID      `json:"id"`
	UserID    uuid.UUID      `json:"user_id"`
	Items     []CartItemView `json:"items"`
	Subtotal  int64          `json:"subtotal"`
	Currency  string         `json:"currency"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type Address struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"user_id"`
	Label       *string   `json:"label,omitempty"`
	FullName    string    `json:"full_name"`
	Phone       string    `json:"phone"`
	AddressLine string    `json:"address_line"`
	City        string    `json:"city"`
	State       string    `json:"state"`
	Pincode     string    `json:"pincode"`
	Country     string    `json:"country"`
	IsDefault   bool      `json:"is_default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type DiscountType string

const (
	DiscountFlat       DiscountType = "flat"
	DiscountPercentage DiscountType = "percentage"
)

type Coupon struct {
	ID                uuid.UUID    `json:"id"`
	Code              string       `json:"code"`
	DiscountType      DiscountType `json:"discount_type"`
	Value             int          `json:"value"`
	MinOrderAmount    *int64       `json:"min_order_amount,omitempty"`
	MaxDiscountAmount *int64       `json:"max_discount_amount,omitempty"`
	UsageLimit        *int         `json:"usage_limit,omitempty"`
	UsedCount         int          `json:"used_count"`
	ValidFrom         time.Time    `json:"valid_from"`
	ValidUntil        time.Time    `json:"valid_until"`
	IsActive          bool         `json:"is_active"`
	CreatedAt         time.Time    `json:"created_at"`
	UpdatedAt         time.Time    `json:"updated_at"`
}

type CouponValidationResult struct {
	Code           string       `json:"code"`
	DiscountType   DiscountType `json:"discount_type"`
	Value          int          `json:"value"`
	Subtotal       int64        `json:"subtotal"`
	DiscountAmount int64        `json:"discount_amount"`
	FinalAmount    int64        `json:"final_amount"`
	Currency       string       `json:"currency"`
}

type OrderStatus string

const (
	OrderPlaced    OrderStatus = "placed"
	OrderPreparing OrderStatus = "preparing"
	OrderShipped   OrderStatus = "shipped"
	OrderDelivered OrderStatus = "delivered"
	OrderCompleted OrderStatus = "completed"
	OrderCancelled OrderStatus = "cancelled"
)

type Order struct {
	ID                  uuid.UUID   `json:"id"`
	OrderNumber         string      `json:"order_number"`
	UserID              uuid.UUID   `json:"user_id"`
	CouponID            *uuid.UUID  `json:"coupon_id,omitempty"`
	Subtotal            int64       `json:"subtotal"`
	ShippingFee         int64       `json:"shipping_fee"`
	DiscountAmount      int64       `json:"discount_amount"`
	TotalAmount         int64       `json:"total_amount"`
	Currency            string      `json:"currency"`
	Status              OrderStatus `json:"status"`
	ShippingFullName    string      `json:"shipping_full_name"`
	ShippingPhone       string      `json:"shipping_phone"`
	ShippingAddressLine string      `json:"shipping_address_line"`
	ShippingCity        string      `json:"shipping_city"`
	ShippingState       string      `json:"shipping_state"`
	ShippingPincode     string      `json:"shipping_pincode"`
	ShippingCountry     string      `json:"shipping_country"`
	CreatedAt           time.Time   `json:"created_at"`
	UpdatedAt           time.Time   `json:"updated_at"`
}

type OrderItem struct {
	ID          uuid.UUID  `json:"id"`
	OrderID     uuid.UUID  `json:"order_id"`
	ArtworkID   *uuid.UUID `json:"artwork_id,omitempty"`
	ArtistID    uuid.UUID  `json:"artist_id"`
	ArtworkName string     `json:"artwork_name"`
	Price       int64      `json:"price"`
	Quantity    int        `json:"quantity"`
	CreatedAt   time.Time  `json:"created_at"`
}

type OrderStatusHistory struct {
	ID        uuid.UUID   `json:"id"`
	OrderID   uuid.UUID   `json:"order_id"`
	Status    OrderStatus `json:"status"`
	Note      *string     `json:"note,omitempty"`
	ChangedBy *uuid.UUID  `json:"changed_by,omitempty"`
	CreatedAt time.Time   `json:"created_at"`
}

type OrderDetail struct {
	Order
	Items         []OrderItem          `json:"items"`
	StatusHistory []OrderStatusHistory `json:"status_history"`
}
