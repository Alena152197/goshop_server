package repository

import (
	"goshop_server/internal/model"

	"gorm.io/gorm"
)

// CategoryRepository for Category CRUD.
type CategoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository returns CategoryRepository.
func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

// ListAll returns categories (flat), optionally only active.
func (r *CategoryRepository) ListAll(activeOnly bool) ([]model.Category, error) {
	var list []model.Category
	q := r.db.Order("sort_order, id")
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	err := q.Find(&list).Error
	return list, err
}

// GetByID returns category by id.
func (r *CategoryRepository) GetByID(id uint) (*model.Category, error) {
	var c model.Category
	err := r.db.First(&c, id).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// GetBySlug returns category by slug.
func (r *CategoryRepository) GetBySlug(slug string) (*model.Category, error) {
	var c model.Category
	err := r.db.Where("slug = ?", slug).First(&c).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// Create category.
func (r *CategoryRepository) Create(c *model.Category) error {
	return r.db.Create(c).Error
}

// Update category.
func (r *CategoryRepository) Update(c *model.Category) error {
	return r.db.Save(c).Error
}

// Delete category.
func (r *CategoryRepository) Delete(id uint) error {
	return r.db.Delete(&model.Category{}, id).Error
}
