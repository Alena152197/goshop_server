package repository

import (
	"goshop_server/internal/model"

	"gorm.io/gorm"
)

// SupplierRepository for Supplier CRUD.
type SupplierRepository struct {
	db *gorm.DB
}

// NewSupplierRepository returns SupplierRepository.
func NewSupplierRepository(db *gorm.DB) *SupplierRepository {
	return &SupplierRepository{db: db}
}

// ListAll returns suppliers (optionally active only).
func (r *SupplierRepository) ListAll(activeOnly bool) ([]model.Supplier, error) {
	var list []model.Supplier
	q := r.db.Order("sort_order, id")
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	err := q.Find(&list).Error
	return list, err
}

// GetByID returns supplier by id.
func (r *SupplierRepository) GetByID(id uint) (*model.Supplier, error) {
	var s model.Supplier
	err := r.db.First(&s, id).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// GetBySlug returns supplier by slug.
func (r *SupplierRepository) GetBySlug(slug string) (*model.Supplier, error) {
	var s model.Supplier
	err := r.db.Where("slug = ?", slug).First(&s).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// Create supplier.
func (r *SupplierRepository) Create(s *model.Supplier) error {
	return r.db.Create(s).Error
}

// Update supplier.
func (r *SupplierRepository) Update(s *model.Supplier) error {
	return r.db.Save(s).Error
}

// Delete supplier.
func (r *SupplierRepository) Delete(id uint) error {
	return r.db.Delete(&model.Supplier{}, id).Error
}
