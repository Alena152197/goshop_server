package repository

import (
	"goshop_server/internal/model"

	"gorm.io/gorm"
)

// CartRepository for Cart and CartItem.
type CartRepository struct {
	db *gorm.DB
}

// NewCartRepository returns CartRepository.
func NewCartRepository(db *gorm.DB) *CartRepository {
	return &CartRepository{db: db}
}

// GetOrCreateForUser returns cart for user, creating if not exists.
func (r *CartRepository) GetOrCreateForUser(userID uint) (*model.Cart, error) {
	var cart model.Cart
	err := r.db.
		Where("user_id = ?", userID).
		Preload("CartItems").
		Preload("CartItems.Product").
		Preload("CartItems.Product.ProductImages").
		Preload("CartItems.Product.Brand").
		First(&cart).Error
	if err == nil {
		return &cart, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	cart = model.Cart{UserID: userID}
	if err := r.db.Create(&cart).Error; err != nil {
		return nil, err
	}
	return &cart, nil
}

// AddItem adds or updates cart item. Returns cart item and whether it was updated.
func (r *CartRepository) AddItem(cartID, productID uint, productVariantID *uint, quantity int) (*model.CartItem, bool, error) {
	var item model.CartItem
	err := r.db.Where("cart_id = ? AND product_id = ?", cartID, productID).First(&item).Error
	if err == nil {
		item.Quantity += quantity
		if item.Quantity <= 0 {
			if e := r.db.Delete(&item).Error; e != nil {
				return nil, true, e
			}
			return nil, true, nil
		}
		if productVariantID != nil {
			item.ProductVariantID = productVariantID
		}
		if err := r.db.Save(&item).Error; err != nil {
			return nil, true, err
		}
		return &item, true, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, false, err
	}
	item = model.CartItem{
		CartID:           cartID,
		ProductID:        productID,
		ProductVariantID:  productVariantID,
		Quantity:         quantity,
	}
	if err := r.db.Create(&item).Error; err != nil {
		return nil, false, err
	}
	return &item, false, nil
}

// UpdateItemQuantity sets quantity for cart item. If quantity <= 0, deletes item.
func (r *CartRepository) UpdateItemQuantity(cartID, itemID uint, quantity int) error {
	var item model.CartItem
	if err := r.db.Where("cart_id = ? AND id = ?", cartID, itemID).First(&item).Error; err != nil {
		return err
	}
	if quantity <= 0 {
		return r.db.Delete(&item).Error
	}
	item.Quantity = quantity
	return r.db.Save(&item).Error
}

// DeleteItem removes cart item.
func (r *CartRepository) DeleteItem(cartID, itemID uint) error {
	return r.db.Where("cart_id = ? AND id = ?", cartID, itemID).Delete(&model.CartItem{}).Error
}
