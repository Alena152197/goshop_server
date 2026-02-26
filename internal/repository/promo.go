package repository

import (
	"goshop_server/internal/model"

	"gorm.io/gorm"
)

// PromoCodeRepository for PromoCode CRUD.
type PromoCodeRepository struct {
	db *gorm.DB
}

// NewPromoCodeRepository returns PromoCodeRepository.
func NewPromoCodeRepository(db *gorm.DB) *PromoCodeRepository {
	return &PromoCodeRepository{db: db}
}

// ListAll returns promo codes.
func (r *PromoCodeRepository) ListAll() ([]model.PromoCode, error) {
	var list []model.PromoCode
	err := r.db.Order("id DESC").Find(&list).Error
	return list, err
}

// GetByID returns by id.
func (r *PromoCodeRepository) GetByID(id uint) (*model.PromoCode, error) {
	var p model.PromoCode
	err := r.db.First(&p, id).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// GetByCode returns by code.
func (r *PromoCodeRepository) GetByCode(code string) (*model.PromoCode, error) {
	var p model.PromoCode
	err := r.db.Where("code = ? AND is_active = ?", code, true).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// Create promo code.
func (r *PromoCodeRepository) Create(p *model.PromoCode) error {
	return r.db.Create(p).Error
}

// Update promo code.
func (r *PromoCodeRepository) Update(p *model.PromoCode) error {
	return r.db.Save(p).Error
}

// Delete promo code.
func (r *PromoCodeRepository) Delete(id uint) error {
	return r.db.Delete(&model.PromoCode{}, id).Error
}
