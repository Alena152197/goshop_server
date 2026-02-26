package handler

import (
	"net/http"
	"strconv"

	"goshop_server/internal/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// WishlistGet returns current user's wishlist.
func WishlistGet(c *gin.Context) {
	userID := c.MustGet("userId").(uint)
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewWishlistRepository(db)
	list, err := repo.ListByUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list"})
		return
	}
	c.JSON(http.StatusOK, list)
}

// WishlistAdd adds product to wishlist.
func WishlistAdd(c *gin.Context) {
	userID := c.MustGet("userId").(uint)
	productIDStr := c.Param("productId")
	productID, err := strconv.ParseUint(productIDStr, 10, 32)
	if err != nil || productID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid productId"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	var exists bool
	db.Raw("SELECT 1 FROM products WHERE id = ?", productID).Scan(&exists)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}
	repo := repository.NewWishlistRepository(db)
	if err := repo.Add(userID, uint(productID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to add"})
		return
	}
	list, _ := repo.ListByUser(userID)
	c.JSON(http.StatusOK, list)
}

// WishlistRemove removes product from wishlist.
func WishlistRemove(c *gin.Context) {
	userID := c.MustGet("userId").(uint)
	productIDStr := c.Param("productId")
	productID, err := strconv.ParseUint(productIDStr, 10, 32)
	if err != nil || productID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid productId"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewWishlistRepository(db)
	if err := repo.Remove(userID, uint(productID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to remove"})
		return
	}
	list, _ := repo.ListByUser(userID)
	c.JSON(http.StatusOK, list)
}
