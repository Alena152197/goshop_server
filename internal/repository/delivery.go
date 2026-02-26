package repository

import (
	"goshop_server/internal/model"

	"gorm.io/gorm"
)

// DeliveryOptionRepository for DeliveryOption.
type DeliveryOptionRepository struct {
	db *gorm.DB
}

// NewDeliveryOptionRepository returns DeliveryOptionRepository.
func NewDeliveryOptionRepository(db *gorm.DB) *DeliveryOptionRepository {
	return &DeliveryOptionRepository{db: db}
}

// ListActive returns active delivery options ordered by sort.
func (r *DeliveryOptionRepository) ListActive() ([]model.DeliveryOption, error) {
	var list []model.DeliveryOption
	err := r.db.Where("is_active = ?", true).Order("sort_order, id").Find(&list).Error
	return list, err
}

// GetByID returns delivery option by id.
func (r *DeliveryOptionRepository) GetByID(id uint) (*model.DeliveryOption, error) {
	var d model.DeliveryOption
	err := r.db.First(&d, id).Error
	if err != nil {
		return nil, err
	}
	return &d, nil
}
