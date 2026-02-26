package handler

import (
	"net/http"

	"goshop_server/internal/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// DeliveryOptionsList returns active delivery options (public).
func DeliveryOptionsList(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewDeliveryOptionRepository(db)
	list, err := repo.ListActive()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list"})
		return
	}
	c.JSON(http.StatusOK, list)
}
