package repository

import (
	"goshop_server/internal/model"

	"gorm.io/gorm"
)

// SiteRepository for Site singleton.
type SiteRepository struct {
	db *gorm.DB
}

// NewSiteRepository returns SiteRepository.
func NewSiteRepository(db *gorm.DB) *SiteRepository {
	return &SiteRepository{db: db}
}

// GetByID returns site by id (usually 1).
func (r *SiteRepository) GetByID(id uint) (*model.Site, error) {
	var s model.Site
	err := r.db.First(&s, id).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// GetSingleton returns the first (and usually only) site.
func (r *SiteRepository) GetSingleton() (*model.Site, error) {
	var s model.Site
	err := r.db.First(&s).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}
