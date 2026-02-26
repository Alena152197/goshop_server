package handler

import (
	"net/http"
	"strconv"

	"goshop_server/internal/model"
	"goshop_server/internal/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ProductReviewsList returns approved reviews for product by slug (public).
func ProductReviewsList(c *gin.Context) {
	slug := c.Param("slug")
	if slug == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "slug required"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	productRepo := repository.NewProductRepository(db)
	product, err := productRepo.GetBySlugPublic(slug)
	if err != nil || product == nil || product.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}
	reviewRepo := repository.NewReviewRepository(db)
	list, err := reviewRepo.ListByProduct(product.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load reviews"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"reviews": list})
}

// CreateReviewRequest body.
type CreateReviewRequest struct {
	Rating  int    `json:"rating" binding:"required,min=1,max=5"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
}

// CreateReview creates review for product (auth required); status pending until moderation.
func CreateReview(c *gin.Context) {
	slug := c.Param("slug")
	if slug == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "slug required"})
		return
	}
	userID, _ := c.Get("userId")
	if userID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	uid := userID.(uint)
	var req CreateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	productRepo := repository.NewProductRepository(db)
	product, err := productRepo.GetBySlugPublic(slug)
	if err != nil || product == nil || product.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}
	reviewRepo := repository.NewReviewRepository(db)
	review := &model.Review{
		ProductID: product.ID,
		UserID:    uid,
		Rating:    req.Rating,
		Title:     req.Title,
		Comment:   req.Comment,
		Status:    model.ReviewStatusPending,
	}
	if err := reviewRepo.Create(review); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create review"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"review": review})
}

// AdminReviewsList returns all reviews with pagination (admin/manager).
func AdminReviewsList(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	repo := repository.NewReviewRepository(db)
	list, total, err := repo.ListAll(limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load reviews"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"reviews": list, "total": total})
}

// AdminReviewModerateRequest body.
type AdminReviewModerateRequest struct {
	Status        string `json:"status"` // approved | rejected
	ModeratorNote string `json:"moderatorNote"`
}

// AdminReviewModerate updates review status (admin/manager).
func AdminReviewModerate(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req AdminReviewModerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if req.Status != model.ReviewStatusApproved && req.Status != model.ReviewStatusRejected {
		c.JSON(http.StatusBadRequest, gin.H{"error": "status must be approved or rejected"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewReviewRepository(db)
	review, err := repo.GetByID(uint(id))
	if err != nil || review == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "review not found"})
		return
	}
	review.Status = req.Status
	review.ModeratorNote = req.ModeratorNote
	if err := repo.Update(review); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update review"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"review": review})
}
