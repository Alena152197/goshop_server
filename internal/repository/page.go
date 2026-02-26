package repository

import (
	"goshop_server/internal/model"

	"gorm.io/gorm"
)

// PageRepository for Page CRUD.
type PageRepository struct {
	db *gorm.DB
}

// NewPageRepository returns PageRepository.
func NewPageRepository(db *gorm.DB) *PageRepository {
	return &PageRepository{db: db}
}

// ListAll returns pages ordered by sort.
func (r *PageRepository) ListAll() ([]model.Page, error) {
	var list []model.Page
	err := r.db.Order("sort_order, id").Find(&list).Error
	return list, err
}

// GetBySlug returns page by slug (public: is_published only).
func (r *PageRepository) GetBySlugPublic(slug string) (*model.Page, error) {
	var p model.Page
	err := r.db.Where("slug = ? AND is_published = ?", slug, true).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// GetByID returns page by id.
func (r *PageRepository) GetByID(id uint) (*model.Page, error) {
	var p model.Page
	err := r.db.First(&p, id).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// Create page.
func (r *PageRepository) Create(p *model.Page) error {
	return r.db.Create(p).Error
}

// Update page.
func (r *PageRepository) Update(p *model.Page) error {
	return r.db.Save(p).Error
}

// Delete page.
func (r *PageRepository) Delete(id uint) error {
	return r.db.Delete(&model.Page{}, id).Error
}
