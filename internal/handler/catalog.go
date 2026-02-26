package handler

import (
	"net/http"
	"strconv"

	"goshop_server/internal/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// CategoriesList returns list of categories (public).
func CategoriesList(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewCategoryRepository(db)
	list, err := repo.ListAll(true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list categories"})
		return
	}
	c.JSON(http.StatusOK, list)
}

// ProductsList returns paginated products (public: published and in stock).
func ProductsList(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewProductRepository(db)
	var catID, brandID *uint
	if s := c.Query("categoryId"); s != "" {
		id, _ := strconv.ParseUint(s, 10, 32)
		if id > 0 {
			u := uint(id)
			catID = &u
		}
	}
	if s := c.Query("brandId"); s != "" {
		id, _ := strconv.ParseUint(s, 10, 32)
		if id > 0 {
			u := uint(id)
			brandID = &u
		}
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	query := c.Query("q")
	f := repository.ListFilter{CategoryID: catID, BrandID: brandID, Query: query, Limit: limit, Offset: offset}
	list, total, err := repo.List(f, true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list products"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": list, "total": total})
}

// ProductBySlug returns one product by slug (public).
func ProductBySlug(c *gin.Context) {
	slug := c.Param("slug")
	if slug == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "slug required"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewProductRepository(db)
	p, err := repo.GetBySlugPublic(slug)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load product"})
		return
	}
	c.JSON(http.StatusOK, p)
}
