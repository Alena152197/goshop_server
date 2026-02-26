package model

import (
	"time"

	"gorm.io/gorm"
)

// Review statuses.
const (
	ReviewStatusPending  = "pending"
	ReviewStatusApproved = "approved"
	ReviewStatusRejected = "rejected"
)

// Review on product.
type Review struct {
	ID               uint           `gorm:"primaryKey" json:"id"`
	ProductID        uint           `gorm:"not null;index" json:"productId"`
	UserID           uint           `gorm:"not null" json:"userId"`
	Rating           int            `gorm:"not null" json:"rating"`
	Title            string         `json:"title"`
	Comment          string         `json:"comment"`
	Images           JSONMap        `gorm:"type:jsonb" json:"images"`
	VerifiedPurchase bool           `json:"verifiedPurchase"`
	Status           string         `gorm:"default:pending;index" json:"status"`
	ModeratorNote    string         `json:"moderatorNote"`
	CreatedAt        time.Time      `json:"createdAt"`
	UpdatedAt        time.Time      `json:"updatedAt"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`

	Product Product `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE" json:"-"`
	User    User    `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
}

// TableName for Review.
func (Review) TableName() string { return "reviews" }

// Wishlist user-product.
type Wishlist struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"uniqueIndex:idx_wishlist_user_product;not null" json:"userId"`
	ProductID uint      `gorm:"uniqueIndex:idx_wishlist_user_product;not null" json:"productId"`
	CreatedAt time.Time `json:"createdAt"`

	User    User    `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
	Product Product `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE" json:"-"`
}

// TableName for Wishlist.
func (Wishlist) TableName() string { return "wishlists" }
