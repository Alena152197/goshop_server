package repository

import (
	"goshop_server/internal/model"

	"gorm.io/gorm"
)

// BrandRepository for Brand CRUD.
type BrandRepository struct {
	db *gorm.DB
}

// NewBrandRepository returns BrandRepository.
func NewBrandRepository(db *gorm.DB) *BrandRepository {
	return &BrandRepository{db: db}
}

// ListAll returns brands (optionally active only).
func (r *BrandRepository) ListAll(activeOnly bool) ([]model.Brand, error) {
	var list []model.Brand
	q := r.db.Order("sort_order, id")
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	err := q.Find(&list).Error
	return list, err
}

// GetByID returns brand by id.
func (r *BrandRepository) GetByID(id uint) (*model.Brand, error) {
	var b model.Brand
	err := r.db.First(&b, id).Error
	if err != nil {
		return nil, err
	}
	return &b, nil
}

// GetBySlug returns brand by slug.
func (r *BrandRepository) GetBySlug(slug string) (*model.Brand, error) {
	var b model.Brand
	err := r.db.Where("slug = ?", slug).First(&b).Error
	if err != nil {
		return nil, err
	}
	return &b, nil
}

// Create brand.
func (r *BrandRepository) Create(b *model.Brand) error {
	return r.db.Create(b).Error
}

// Update brand.
func (r *BrandRepository) Update(b *model.Brand) error {
	return r.db.Save(b).Error
}

// Delete brand.
func (r *BrandRepository) Delete(id uint) error {
	return r.db.Delete(&model.Brand{}, id).Error
}
