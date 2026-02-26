package model

import (
	"time"

	"gorm.io/gorm"
)

// Cart one per user.
type Cart struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"uniqueIndex;not null" json:"userId"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	User     User       `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
	CartItems []CartItem `gorm:"foreignKey:CartID" json:"cartItems,omitempty"`
}

// TableName for Cart.
func (Cart) TableName() string { return "carts" }

// CartItem position in cart.
type CartItem struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	CartID           uint      `gorm:"uniqueIndex:idx_cart_product;not null" json:"cartId"`
	ProductID        uint      `gorm:"uniqueIndex:idx_cart_product;not null" json:"productId"`
	ProductVariantID *uint     `json:"productVariantId"`
	Quantity         int       `gorm:"not null" json:"quantity"`
	AddedAt          time.Time `json:"addedAt"`

	Cart          Cart           `gorm:"foreignKey:CartID;constraint:OnDelete:CASCADE" json:"-"`
	// Product and variant are included in cart JSON so frontend can
	// render title, price and images for each cart item.
	Product       Product        `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	ProductVariant *ProductVariant `gorm:"foreignKey:ProductVariantID" json:"-"`
}

// TableName for CartItem.
func (CartItem) TableName() string { return "cart_items" }

// UserAddress saved delivery address.
type UserAddress struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null" json:"userId"`
	Label     string    `json:"label"`
	City      string    `gorm:"not null" json:"city"`
	Street    string    `gorm:"not null" json:"street"`
	Building  string    `json:"building"`
	Apartment string    `json:"apartment"`
	Phone     string    `gorm:"not null" json:"phone"`
	IsDefault bool      `gorm:"default:false" json:"isDefault"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
}

// TableName for UserAddress.
func (UserAddress) TableName() string { return "user_addresses" }

// Order statuses.
const (
	OrderStatusPending   = "pending"
	OrderStatusPaid      = "paid"
	OrderStatusProcessing = "processing"
	OrderStatusShipped   = "shipped"
	OrderStatusDelivered = "delivered"
	OrderStatusCancelled = "cancelled"
)

// Order main.
type Order struct {
	ID                uint       `gorm:"primaryKey" json:"id"`
	UserID            *uint      `json:"userId"`
	GuestEmail        string     `json:"guestEmail"`
	GuestPhone        string     `json:"guestPhone"`
	GuestToken        string     `json:"guestToken"` // optional: for guest to fetch order by id
	UserAddressID     *uint      `json:"userAddressId"`
	AssignedToID      *uint      `json:"assignedToId"`
	Status            string     `gorm:"not null" json:"status"`
	TotalAmount       float64    `gorm:"not null" json:"totalAmount"`
	PromoCodeID       *uint      `json:"promoCodeId"`
	DiscountAmount    float64    `json:"discountAmount"`
	PaymentMethod     string     `json:"paymentMethod"`
	DeliveryOptionID  *uint      `json:"deliveryOptionId"`
	DeliveryPrice     float64    `json:"deliveryPrice"`
	DeliveryDaysMin   int        `json:"deliveryDaysMin"`
	DeliveryDaysMax   int        `json:"deliveryDaysMax"`
	ShippingAddress   JSONMap    `gorm:"type:jsonb" json:"shippingAddress"`
	ClientComment     string     `json:"clientComment"`
	AdminNote         string     `json:"adminNote"`
	CancelReason      string     `json:"cancelReason"`
	CancelledAt       *time.Time `json:"cancelledAt"`
	PaidAt            *time.Time `json:"paidAt"`
	ShippedAt         *time.Time `json:"shippedAt"`
	TrackingNumber    string     `json:"trackingNumber"`
	CreatedAt         time.Time  `json:"createdAt"`
	UpdatedAt         time.Time  `json:"updatedAt"`

	User           *User            `gorm:"foreignKey:UserID" json:"-"`
	UserAddress    *UserAddress     `gorm:"foreignKey:UserAddressID" json:"-"`
	AssignedTo     *User            `gorm:"foreignKey:AssignedToID" json:"-"`
	OrderItems     []OrderItem      `gorm:"foreignKey:OrderID" json:"orderItems,omitempty"`
	OrderStatusHist []OrderStatusHistory `gorm:"foreignKey:OrderID" json:"-"`
	PromoCode      *PromoCode       `gorm:"foreignKey:PromoCodeID" json:"-"`
	DeliveryOption *DeliveryOption  `gorm:"foreignKey:DeliveryOptionID" json:"-"`
	Payments       []Payment        `gorm:"foreignKey:OrderID" json:"-"`
}

// TableName for Order.
func (Order) TableName() string { return "orders" }

// OrderStatusHistory entry.
type OrderStatusHistory struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	OrderID   uint      `gorm:"not null" json:"orderId"`
	Status    string    `gorm:"not null" json:"status"`
	UserID    *uint     `json:"userId"`
	CreatedAt time.Time `json:"createdAt"`

	Order Order `gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE" json:"-"`
	User  *User `gorm:"foreignKey:UserID" json:"-"`
}

// TableName for OrderStatusHistory.
func (OrderStatusHistory) TableName() string { return "order_status_histories" }

// OrderItem position in order.
type OrderItem struct {
	ID               uint       `gorm:"primaryKey" json:"id"`
	OrderID          uint       `gorm:"not null" json:"orderId"`
	ProductID        uint       `gorm:"not null" json:"productId"`
	ProductVariantID *uint      `json:"productVariantId"`
	Quantity         int        `gorm:"not null" json:"quantity"`
	Price            float64    `gorm:"not null" json:"price"`

	Order   Order    `gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE" json:"-"`
	Product Product  `gorm:"foreignKey:ProductID" json:"-"`
	ProductVariant *ProductVariant `gorm:"foreignKey:ProductVariantID" json:"-"`
}

// TableName for OrderItem.
func (OrderItem) TableName() string { return "order_items" }

// Payment statuses.
const (
	PaymentStatusPending   = "pending"
	PaymentStatusSucceeded = "succeeded"
	PaymentStatusFailed    = "failed"
	PaymentStatusRefunded  = "refunded"
)

// Payment YooKassa transaction.
type Payment struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	OrderID      uint      `gorm:"not null;index" json:"orderId"`
	ExternalID   string    `gorm:"index" json:"externalId"`
	Amount       float64   `gorm:"not null" json:"amount"`
	Status       string    `gorm:"not null" json:"status"`
	PaymentMethod string  `json:"paymentMethod"`
	Payload      JSONMap   `gorm:"type:jsonb" json:"payload"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`

	Order Order `gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE" json:"-"`
}

// TableName for Payment.
func (Payment) TableName() string { return "payments" }

// Refund statuses.
const (
	RefundStatusPending   = "pending"
	RefundStatusCompleted = "completed"
	RefundStatusFailed    = "failed"
)

// Refund.
type Refund struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	OrderID   uint       `gorm:"not null" json:"orderId"`
	PaymentID *uint      `json:"paymentId"`
	Amount    float64    `gorm:"not null" json:"amount"`
	Reason    string     `json:"reason"`
	Status    string     `gorm:"not null" json:"status"`
	ExternalID string    `json:"externalId"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
}

// TableName for Refund.
func (Refund) TableName() string { return "refunds" }

// ReturnRequest statuses.
const (
	ReturnRequestPending  = "pending"
	ReturnRequestApproved = "approved"
	ReturnRequestRejected = "rejected"
)

// ReturnRequest.
type ReturnRequest struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	OrderID   uint      `gorm:"not null;index" json:"orderId"`
	UserID    *uint     `json:"userId"`
	Reason    string    `gorm:"not null" json:"reason"`
	Status    string    `gorm:"not null;index" json:"status"`
	AdminNote string    `json:"adminNote"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// TableName for ReturnRequest.
func (ReturnRequest) TableName() string { return "return_requests" }
