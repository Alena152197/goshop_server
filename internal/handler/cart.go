package handler

import (
	"net/http"
	"strconv"

	"goshop_server/internal/model"
	"goshop_server/internal/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// CartGet returns current user's cart.
func CartGet(c *gin.Context) {
	userID := c.MustGet("userId").(uint)
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewCartRepository(db)
	cart, err := repo.GetOrCreateForUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load cart"})
		return
	}
	// Reload with items and product info (including images and brand)
	var full model.Cart
	if err := db.
		Preload("CartItems").
		Preload("CartItems.Product").
		Preload("CartItems.Product.ProductImages").
		Preload("CartItems.Product.Brand").
		First(&full, cart.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load cart"})
		return
	}
	c.JSON(http.StatusOK, full)
}

// CartAddRequest body.
type CartAddRequest struct {
	ProductID        uint  `json:"productId" binding:"required"`
	ProductVariantID *uint `json:"productVariantId"`
	Quantity        int   `json:"quantity" binding:"required,min=1"`
}

// CartAdd adds item to cart; validates quantity <= available stock.
func CartAdd(c *gin.Context) {
	userID := c.MustGet("userId").(uint)
	db := c.MustGet("db").(*gorm.DB)
	var req CartAddRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	prepo := repository.NewProductRepository(db)
	stock, err := prepo.GetStock(req.ProductID, req.ProductVariantID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to check stock"})
		return
	}
	if req.Quantity > stock {
		c.JSON(http.StatusBadRequest, gin.H{"error": "quantity exceeds available stock", "available": stock})
		return
	}
	crepo := repository.NewCartRepository(db)
	cart, err := crepo.GetOrCreateForUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get cart"})
		return
	}
	// Check existing quantity in cart + new <= stock
	var existingQty int
	db.Model(&model.CartItem{}).Where("cart_id = ? AND product_id = ?", cart.ID, req.ProductID).Select("COALESCE(SUM(quantity),0)").Scan(&existingQty)
	if existingQty+req.Quantity > stock {
		c.JSON(http.StatusBadRequest, gin.H{"error": "quantity exceeds available stock", "available": stock})
		return
	}
	_, _, err = crepo.AddItem(cart.ID, req.ProductID, req.ProductVariantID, req.Quantity)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to add to cart"})
		return
	}
	var updated model.Cart
	_ = db.
		Preload("CartItems").
		Preload("CartItems.Product").
		Preload("CartItems.Product.ProductImages").
		Preload("CartItems.Product.Brand").
		First(&updated, cart.ID)
	c.JSON(http.StatusOK, updated)
}

// CartUpdateQuantity updates item quantity (or remove if 0).
func CartUpdateQuantity(c *gin.Context) {
	userID := c.MustGet("userId").(uint)
	db := c.MustGet("db").(*gorm.DB)
	itemID, _ := strconv.ParseUint(c.Param("itemId"), 10, 32)
	if itemID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "itemId required"})
		return
	}
	var req struct {
		Quantity int `json:"quantity" binding:"min=0"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	// Удаление из корзины — только через DELETE; при 0 не удаляем, чтобы минус при 1 шт. не убирал товар
	if req.Quantity <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "use DELETE to remove item from cart"})
		return
	}
	crepo := repository.NewCartRepository(db)
	cart, err := crepo.GetOrCreateForUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get cart"})
		return
	}
	var item model.CartItem
	if err := db.Where("cart_id = ? AND id = ?", cart.ID, itemID).First(&item).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "item not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update"})
		return
	}
	if req.Quantity > 0 {
		prepo := repository.NewProductRepository(db)
		stock, _ := prepo.GetStock(item.ProductID, item.ProductVariantID)
		if req.Quantity > stock {
			c.JSON(http.StatusBadRequest, gin.H{"error": "quantity exceeds available stock", "available": stock})
			return
		}
	}
	if err := crepo.UpdateItemQuantity(cart.ID, uint(itemID), req.Quantity); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update"})
		return
	}
	var updated model.Cart
	_ = db.
		Preload("CartItems").
		Preload("CartItems.Product").
		Preload("CartItems.Product.ProductImages").
		Preload("CartItems.Product.Brand").
		First(&updated, cart.ID)
	c.JSON(http.StatusOK, updated)
}

// CartDeleteItem removes item from cart.
func CartDeleteItem(c *gin.Context) {
	userID := c.MustGet("userId").(uint)
	db := c.MustGet("db").(*gorm.DB)
	itemID, _ := strconv.ParseUint(c.Param("itemId"), 10, 32)
	if itemID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "itemId required"})
		return
	}
	crepo := repository.NewCartRepository(db)
	cart, err := crepo.GetOrCreateForUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get cart"})
		return
	}
	if err := crepo.DeleteItem(cart.ID, uint(itemID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete"})
		return
	}
	var updated model.Cart
	_ = db.
		Preload("CartItems").
		Preload("CartItems.Product").
		Preload("CartItems.Product.ProductImages").
		Preload("CartItems.Product.Brand").
		First(&updated, cart.ID)
	c.JSON(http.StatusOK, updated)
}
