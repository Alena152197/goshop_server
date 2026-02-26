package repository

import (
	"goshop_server/internal/model"

	"gorm.io/gorm"
)

// ProductRepository for Product CRUD.
type ProductRepository struct {
	db *gorm.DB
}

// NewProductRepository returns ProductRepository.
func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// ListFilter for public listing.
type ListFilter struct {
	CategoryID *uint
	BrandID    *uint
	Slug       string
	Query      string // Поисковый запрос (поиск по названию и описанию)
	Limit      int
	Offset     int
}

// List returns products (public: is_published and in_stock).
func (r *ProductRepository) List(f ListFilter, publicOnly bool) ([]model.Product, int64, error) {
	q := r.db.Model(&model.Product{})
	if publicOnly {
		q = q.Where("is_published = ? AND in_stock = ?", true, true)
	}
	if f.CategoryID != nil {
		q = q.Where("category_id = ?", *f.CategoryID)
	}
	if f.BrandID != nil {
		q = q.Where("brand_id = ?", *f.BrandID)
	}
	if f.Slug != "" {
		q = q.Where("slug = ?", f.Slug)
	}
	if f.Query != "" {
		searchPattern := "%" + f.Query + "%"
		q = q.Where("title ILIKE ? OR description ILIKE ?", searchPattern, searchPattern)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	limit := f.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	var list []model.Product
	// Для списка в каталоге сразу подгружаем категорию, бренд и изображения,
	// чтобы на фронте можно было отрисовать обложку товара.
	err := q.
		Preload("Category").
		Preload("Brand").
		Preload("Supplier").
		Preload("ProductImages").
		Offset(f.Offset).
		Limit(limit).
		Order("id DESC").
		Find(&list).Error
	return list, total, err
}

// GetByID returns product by id.
func (r *ProductRepository) GetByID(id uint) (*model.Product, error) {
	var p model.Product
	err := r.db.Preload("Category").Preload("Brand").Preload("Supplier").Preload("ProductImages").First(&p, id).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// GetBySKU returns product by SKU.
func (r *ProductRepository) GetBySKU(sku string) (*model.Product, error) {
	var p model.Product
	err := r.db.Where("sku = ?", sku).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// GetBySlug returns product by slug.
func (r *ProductRepository) GetBySlug(slug string) (*model.Product, error) {
	var p model.Product
	err := r.db.Where("slug = ?", slug).Preload("Category").Preload("Brand").Preload("Supplier").Preload("ProductImages").First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// GetBySlugPublic returns product by slug only if published and in stock.
func (r *ProductRepository) GetBySlugPublic(slug string) (*model.Product, error) {
	var p model.Product
	err := r.db.Where("slug = ? AND is_published = ? AND in_stock = ?", slug, true, true).
		Preload("Category").Preload("Brand").Preload("Supplier").Preload("ProductImages").First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// Create product.
func (r *ProductRepository) Create(p *model.Product) error {
	return r.db.Create(p).Error
}

// Update product.
func (r *ProductRepository) Update(p *model.Product) error {
	return r.db.Save(p).Error
}

// Delete product.
func (r *ProductRepository) Delete(id uint) error {
	return r.db.Delete(&model.Product{}, id).Error
}

// GetStock returns current stock for product (or variant). For product without variants use product.StockQuantity.
func (r *ProductRepository) GetStock(productID uint, variantID *uint) (int, error) {
	if variantID != nil {
		var v model.ProductVariant
		err := r.db.Where("id = ? AND product_id = ?", *variantID, productID).First(&v).Error
		if err != nil {
			return 0, err
		}
		return v.StockQuantity, nil
	}
	var p model.Product
	err := r.db.Select("stock_quantity").First(&p, productID).Error
	if err != nil {
		return 0, err
	}
	return p.StockQuantity, nil
}
