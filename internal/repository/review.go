package repository

import (
	"goshop_server/internal/model"

	"gorm.io/gorm"
)

// ReviewRepository for Review CRUD.
type ReviewRepository struct {
	db *gorm.DB
}

// NewReviewRepository returns ReviewRepository.
func NewReviewRepository(db *gorm.DB) *ReviewRepository {
	return &ReviewRepository{db: db}
}

// ListByProduct returns approved reviews for product (public).
func (r *ReviewRepository) ListByProduct(productID uint) ([]model.Review, error) {
	var list []model.Review
	err := r.db.Where("product_id = ? AND status = ?", productID, model.ReviewStatusApproved).
		Order("created_at DESC").Find(&list).Error
	return list, err
}

// Create review.
func (r *ReviewRepository) Create(review *model.Review) error {
	return r.db.Create(review).Error
}

// GetByID returns review by id.
func (r *ReviewRepository) GetByID(id uint) (*model.Review, error) {
	var rv model.Review
	err := r.db.First(&rv, id).Error
	if err != nil {
		return nil, err
	}
	return &rv, nil
}

// Update review.
func (r *ReviewRepository) Update(review *model.Review) error {
	return r.db.Save(review).Error
}

// ListAll for admin (all statuses).
func (r *ReviewRepository) ListAll(limit, offset int) ([]model.Review, int64, error) {
	var total int64
	r.db.Model(&model.Review{}).Count(&total)
	var list []model.Review
	err := r.db.Preload("Product").Preload("User").Order("created_at DESC").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}
