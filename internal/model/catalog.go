package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// JSONMap for JSON columns.
type JSONMap map[string]interface{}

func (m JSONMap) Value() (driver.Value, error) { return json.Marshal(m) }
func (m *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*m = nil
		return nil
	}
	b, ok := value.([]byte)
	if !ok {
		return errors.New("invalid type for JSONMap")
	}
	return json.Unmarshal(b, m)
}

// JSONStrings for string array in JSON (e.g. tags).
type JSONStrings []string

func (s JSONStrings) Value() (driver.Value, error) { return json.Marshal(s) }
func (s *JSONStrings) Scan(value interface{}) error {
	if value == nil {
		*s = nil
		return nil
	}
	b, ok := value.([]byte)
	if !ok {
		return errors.New("invalid type for JSONStrings")
	}
	return json.Unmarshal(b, s)
}

// Category in tree.
type Category struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	Name          string     `gorm:"not null" json:"name"`
	Slug          string     `gorm:"uniqueIndex;size:200;not null" json:"slug"`
	Description   string     `json:"description"`
	Image         string     `json:"image"`
	ParentID      *uint      `json:"parentId"`
	SortOrder     int        `json:"sortOrder"`
	IsActive      bool       `gorm:"default:true" json:"isActive"`
	MetaTitle     string     `json:"metaTitle"`
	MetaDescription string  `json:"metaDescription"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`

	Parent   *Category   `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Children []Category  `gorm:"foreignKey:ParentID" json:"children,omitempty"`
}

// TableName for Category.
func (Category) TableName() string { return "categories" }

// Brand for products.
type Brand struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"not null" json:"name"`
	Slug        string    `gorm:"uniqueIndex;size:200;not null" json:"slug"`
	Logo        string    `json:"logo"`
	Description string    `json:"description"`
	IsActive    bool      `gorm:"default:true" json:"isActive"`
	SortOrder   int       `json:"sortOrder"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// TableName for Brand.
func (Brand) TableName() string { return "brands" }

// Supplier для товаров (поставщик).
type Supplier struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"not null" json:"name"`
	Slug        string    `gorm:"uniqueIndex;size:200;not null" json:"slug"`
	Description string    `json:"description"`
	IsActive    bool      `gorm:"default:true" json:"isActive"`
	SortOrder   int       `json:"sortOrder"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// TableName for Supplier.
func (Supplier) TableName() string { return "suppliers" }

// Unit of measure.
type Unit struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"not null" json:"name"`
	Slug      string    `gorm:"uniqueIndex;size:200;not null" json:"slug"`
	Symbol    string    `json:"symbol"`
	SortOrder int       `json:"sortOrder"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// TableName for Unit.
func (Unit) TableName() string { return "units" }

// Product card.
type Product struct {
	ID              uint        `gorm:"primaryKey" json:"id"`
	SKU             string      `gorm:"not null" json:"sku"`
	Slug            string      `gorm:"uniqueIndex;size:200;not null" json:"slug"`
	Title           string      `gorm:"not null" json:"title"`
	Description     string      `json:"description"`
	CategoryID      *uint       `json:"categoryId"`
	BrandID         *uint       `json:"brandId"`
	SupplierID      *uint       `json:"supplierId"`
	UnitID          *uint       `json:"unitId"`
	Tags            JSONStrings `gorm:"type:jsonb" json:"tags"`
	Price           float64     `gorm:"not null" json:"price"`
	DiscountPrice   float64     `json:"discountPrice"`
	Unit            string      `gorm:"default:piece" json:"unit"`
	StockQuantity   int         `gorm:"default:0" json:"stockQuantity"`
	InStock         bool        `gorm:"default:true" json:"inStock"`
	IsPublished     bool        `gorm:"default:true" json:"isPublished"`
	DeliveryTime    string      `json:"deliveryTime"`
	Rating          float64     `json:"rating"`
	Specifications  JSONMap     `gorm:"type:jsonb" json:"specifications"`
	MetaTitle       string      `json:"metaTitle"`
	MetaDescription string      `json:"metaDescription"`
	CreatedAt       time.Time   `json:"createdAt"`
	UpdatedAt       time.Time   `json:"updatedAt"`

	Category        *Category        `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Brand           *Brand           `gorm:"foreignKey:BrandID" json:"brand,omitempty"`
	Supplier        *Supplier       `gorm:"foreignKey:SupplierID" json:"supplier,omitempty"`
	UnitRef         *Unit            `gorm:"foreignKey:UnitID" json:"-"`
	ProductImages   []ProductImage   `gorm:"foreignKey:ProductID" json:"productImages,omitempty"`
	ProductVariants []ProductVariant `gorm:"foreignKey:ProductID" json:"productVariants,omitempty"`
}

// TableName for Product.
func (Product) TableName() string { return "products" }

// ProductImage with order.
type ProductImage struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ProductID uint      `gorm:"not null" json:"productId"`
	URL       string    `gorm:"not null" json:"url"`
	Alt       string    `json:"alt"`
	SortOrder int       `json:"sortOrder"`
	CreatedAt time.Time `json:"createdAt"`

	Product Product `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE" json:"-"`
}

// TableName for ProductImage.
func (ProductImage) TableName() string { return "product_images" }

// ProductVariant (size, color, etc.).
type ProductVariant struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	ProductID      uint       `gorm:"not null" json:"productId"`
	SKU            string     `gorm:"uniqueIndex;not null" json:"sku"`
	Name           string     `json:"name"`
	Price          float64    `gorm:"not null" json:"price"`
	DiscountPrice  *float64   `json:"discountPrice"`
	StockQuantity  int        `gorm:"default:0" json:"stockQuantity"`
	SortOrder      int       `json:"sortOrder"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`

	Product Product `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE" json:"-"`
}

// TableName for ProductVariant.
func (ProductVariant) TableName() string { return "product_variants" }

// ProductCategory many-to-many (additional categories).
type ProductCategory struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	ProductID  uint      `gorm:"uniqueIndex:idx_product_category;not null" json:"productId"`
	CategoryID uint      `gorm:"uniqueIndex:idx_product_category;not null" json:"categoryId"`
	SortOrder  *int      `json:"sortOrder"`
	CreatedAt  time.Time `json:"createdAt"`

	Product  Product  `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE" json:"-"`
	Category Category `gorm:"foreignKey:CategoryID;constraint:OnDelete:CASCADE" json:"-"`
}

// TableName for ProductCategory.
func (ProductCategory) TableName() string { return "product_categories" }

// Tag for filtering.
type Tag struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"not null" json:"name"`
	Slug      string    `gorm:"uniqueIndex;size:200;not null" json:"slug"`
	SortOrder int       `json:"sortOrder"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// TableName for Tag.
func (Tag) TableName() string { return "tags" }

// ProductTag many-to-many.
type ProductTag struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	ProductID uint      `gorm:"uniqueIndex:idx_product_tag;not null" json:"productId"`
	TagID     uint      `gorm:"uniqueIndex:idx_product_tag;not null" json:"tagId"`
	CreatedAt time.Time `json:"createdAt"`

	Product Product `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE" json:"-"`
	Tag     Tag     `gorm:"foreignKey:TagID;constraint:OnDelete:CASCADE" json:"-"`
}

// TableName for ProductTag.
func (ProductTag) TableName() string { return "product_tags" }

// RelatedProduct for "related products" block.
type RelatedProduct struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	ProductID        uint      `gorm:"uniqueIndex:idx_related;not null" json:"productId"`
	RelatedProductID uint      `gorm:"uniqueIndex:idx_related;not null" json:"relatedProductId"`
	SortOrder        *int     `json:"sortOrder"`
	CreatedAt        time.Time `json:"createdAt"`
}

// TableName for RelatedProduct.
func (RelatedProduct) TableName() string { return "related_products" }

// StockAlert status.
const (
	StockAlertPending  = "pending"
	StockAlertNotified = "notified"
)

// StockAlert notify when in stock.
type StockAlert struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	ProductID  uint       `gorm:"not null;index:idx_stock_alert_product" json:"productId"`
	Email      string     `gorm:"not null" json:"email"`
	UserID     *uint      `json:"userId"`
	Status     string     `gorm:"default:pending" json:"status"`
	NotifiedAt *time.Time `json:"notifiedAt"`
	CreatedAt  time.Time  `json:"createdAt"`
}

// TableName for StockAlert.
func (StockAlert) TableName() string { return "stock_alerts" }
