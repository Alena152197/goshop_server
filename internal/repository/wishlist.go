package repository

import (
	"goshop_server/internal/model"

	"gorm.io/gorm"
)

// WishlistRepository for Wishlist.
type WishlistRepository struct {
	db *gorm.DB
}

// NewWishlistRepository returns WishlistRepository.
func NewWishlistRepository(db *gorm.DB) *WishlistRepository {
	return &WishlistRepository{db: db}
}

// ListByUser returns user wishlist with products.
func (r *WishlistRepository) ListByUser(userID uint) ([]model.Wishlist, error) {
	var list []model.Wishlist
	err := r.db.Where("user_id = ?", userID).Preload("Product").Find(&list).Error
	return list, err
}

// Add adds product to wishlist.
func (r *WishlistRepository) Add(userID, productID uint) error {
	var w model.Wishlist
	if err := r.db.Where("user_id = ? AND product_id = ?", userID, productID).First(&w).Error; err == nil {
		return nil
	}
	return r.db.Create(&model.Wishlist{UserID: userID, ProductID: productID}).Error
}

// Remove removes product from wishlist.
func (r *WishlistRepository) Remove(userID, productID uint) error {
	return r.db.Where("user_id = ? AND product_id = ?", userID, productID).Delete(&model.Wishlist{}).Error
}
