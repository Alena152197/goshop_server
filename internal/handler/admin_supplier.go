package handler

import (
	"net/http"
	"strconv"

	"goshop_server/internal/model"
	"goshop_server/internal/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// AdminSuppliersList returns all suppliers.
func AdminSuppliersList(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewSupplierRepository(db)
	list, err := repo.ListAll(false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list"})
		return
	}
	c.JSON(http.StatusOK, list)
}

// AdminSupplierCreate creates supplier.
func AdminSupplierCreate(c *gin.Context) {
	var body model.Supplier
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewSupplierRepository(db)
	if err := repo.Create(&body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create"})
		return
	}
	c.JSON(http.StatusCreated, body)
}

// AdminSupplierUpdate updates supplier.
func AdminSupplierUpdate(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body model.Supplier
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewSupplierRepository(db)
	existing, err := repo.GetByID(uint(id))
	if err != nil || existing.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "supplier not found"})
		return
	}
	body.ID = existing.ID
	body.CreatedAt = existing.CreatedAt
	if err := repo.Update(&body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update"})
		return
	}
	c.JSON(http.StatusOK, body)
}

// AdminSupplierDelete deletes supplier.
func AdminSupplierDelete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewSupplierRepository(db)
	if err := repo.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
