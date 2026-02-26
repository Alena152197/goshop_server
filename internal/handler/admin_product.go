package handler

import (
	"net/http"
	"strconv"

	"goshop_server/internal/audit"
	"goshop_server/internal/model"
	"goshop_server/internal/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// AdminProductsList returns products (all, not only published).
func AdminProductsList(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewProductRepository(db)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	f := repository.ListFilter{Limit: limit, Offset: offset}
	list, total, err := repo.List(f, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": list, "total": total})
}

// AdminProductGet returns product by id.
func AdminProductGet(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewProductRepository(db)
	p, err := repo.GetByID(uint(id))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load"})
		return
	}
	c.JSON(http.StatusOK, p)
}

// AdminProductCreate creates product.
func AdminProductCreate(c *gin.Context) {
	var body model.Product
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if body.Unit == "" {
		body.Unit = "piece"
	}
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewProductRepository(db)
	if err := repo.Create(&body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create"})
		return
	}
	var uid *uint
	if u, ok := c.Get("userId"); ok {
		u2 := u.(uint)
		uid = &u2
	}
	_ = audit.Log(db, uid, "Product", body.ID, model.AuditActionCreate, nil, c.ClientIP())
	c.JSON(http.StatusCreated, body)
}

// AdminProductUpdate updates product.
func AdminProductUpdate(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body model.Product
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewProductRepository(db)
	existing, err := repo.GetByID(uint(id))
	if err != nil || existing.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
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

// AdminProductDelete deletes product.
func AdminProductDelete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewProductRepository(db)
	if err := repo.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete"})
		return
	}
	var uid *uint
	if u, ok := c.Get("userId"); ok {
		u2 := u.(uint)
		uid = &u2
	}
	_ = audit.Log(db, uid, "Product", uint(id), model.AuditActionDelete, nil, c.ClientIP())
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
