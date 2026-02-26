package handler

import (
	"net/http"
	"strconv"

	"goshop_server/internal/model"
	"goshop_server/internal/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// AdminCategoriesList returns all categories (admin/manager).
func AdminCategoriesList(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewCategoryRepository(db)
	list, err := repo.ListAll(false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list"})
		return
	}
	c.JSON(http.StatusOK, list)
}

// AdminCategoryCreate creates category.
func AdminCategoryCreate(c *gin.Context) {
	var body model.Category
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewCategoryRepository(db)
	if err := repo.Create(&body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create"})
		return
	}
	c.JSON(http.StatusCreated, body)
}

// AdminCategoryUpdate updates category.
func AdminCategoryUpdate(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body model.Category
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewCategoryRepository(db)
	cat, err := repo.GetByID(uint(id))
	if err != nil || cat.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "category not found"})
		return
	}
	body.ID = cat.ID
	body.CreatedAt = cat.CreatedAt
	if err := repo.Update(&body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update"})
		return
	}
	c.JSON(http.StatusOK, body)
}

// AdminCategoryDelete deletes category.
func AdminCategoryDelete(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id required"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	uid, err := strconv.ParseUint(id, 10, 32)
	if err != nil || uid == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	repo := repository.NewCategoryRepository(db)
	if err := repo.Delete(uint(uid)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
