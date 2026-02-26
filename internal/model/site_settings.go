package model

import (
	"time"
)

// Site singleton (store name and meta).
type Site struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	Name          string    `json:"name"`
	Tagline       string    `json:"tagline"`
	MetaTitle     string    `json:"metaTitle"`
	MetaDescription string  `json:"metaDescription"`
	Logo          string    `json:"logo"`
	Favicon       string    `json:"favicon"`
	OgImage       string    `json:"ogImage"`
	ContactEmail  string    `json:"contactEmail"`
	ContactPhone  string    `json:"contactPhone"`
	Address       string    `json:"address"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

// TableName for Site.
func (Site) TableName() string { return "sites" }

// Settings key-value.
type Settings struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Key       string    `gorm:"uniqueIndex;not null" json:"key"`
	Value     string    `gorm:"type:text" json:"value"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// TableName for Settings.
func (Settings) TableName() string { return "settings" }

// Page static content.
type Page struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	Slug          string    `gorm:"uniqueIndex;size:200;not null" json:"slug"`
	Title         string    `gorm:"not null" json:"title"`
	Body          string    `gorm:"type:text" json:"body"`
	MetaTitle     string    `json:"metaTitle"`
	MetaDescription string  `json:"metaDescription"`
	IsPublished   bool      `gorm:"default:true" json:"isPublished"`
	SortOrder     int       `json:"sortOrder"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

// TableName for Page.
func (Page) TableName() string { return "pages" }

// PromoCode types.
const (
	PromoTypePercent = "percent"
	PromoTypeFixed   = "fixed"
)

// PromoCode.
type PromoCode struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	Code           string     `gorm:"uniqueIndex;not null" json:"code"`
	Type           string     `gorm:"not null" json:"type"`
	Value          float64    `gorm:"not null" json:"value"`
	MinOrderAmount float64    `json:"minOrderAmount"`
	ValidFrom      *time.Time `json:"validFrom"`
	ValidTo        *time.Time `json:"validTo"`
	UsageLimit     int        `json:"usageLimit"`
	UsedCount      int        `gorm:"default:0" json:"usedCount"`
	MaxUsesPerUser *int      `json:"maxUsesPerUser"`
	IsActive       bool      `gorm:"default:true" json:"isActive"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
}

// TableName for PromoCode.
func (PromoCode) TableName() string { return "promo_codes" }

// DeliveryOption.
type DeliveryOption struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"not null" json:"name"`
	Slug        string    `gorm:"uniqueIndex;size:200;not null" json:"slug"`
	Price       float64   `gorm:"not null" json:"price"`
	DaysMin     int       `json:"daysMin"`
	DaysMax     int       `json:"daysMax"`
	Description string    `json:"description"`
	IsActive    bool      `gorm:"default:true" json:"isActive"`
	SortOrder   int       `json:"sortOrder"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// TableName for DeliveryOption.
func (DeliveryOption) TableName() string { return "delivery_options" }

// NewsletterSubscriber.
type NewsletterSubscriber struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	Email         string     `gorm:"uniqueIndex;not null" json:"email"`
	IsActive      bool       `gorm:"default:true" json:"isActive"`
	SubscribedAt time.Time  `json:"subscribedAt"`
	UnsubscribedAt *time.Time `json:"unsubscribedAt"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}

// TableName for NewsletterSubscriber.
func (NewsletterSubscriber) TableName() string { return "newsletter_subscribers" }
