package database

import (
	"log"

	"goshop_server/internal/model"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Open connects to PostgreSQL and returns GORM DB.
func Open(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return db, nil
}

// Migrate runs AutoMigrate for all models and ensures indexes from database.md.
func Migrate(db *gorm.DB) error {
	models := []interface{}{
		&model.User{},
		&model.RefreshToken{},
		&model.PasswordResetToken{},
		&model.Account{},
		&model.Category{},
		&model.Brand{},
		&model.Supplier{},
		&model.Unit{},
		&model.Product{},
		&model.ProductImage{},
		&model.ProductVariant{},
		&model.ProductCategory{},
		&model.Tag{},
		&model.ProductTag{},
		&model.RelatedProduct{},
		&model.StockAlert{},
		&model.Cart{},
		&model.CartItem{},
		&model.UserAddress{},
		&model.Order{},
		&model.OrderStatusHistory{},
		&model.OrderItem{},
		&model.Payment{},
		&model.Refund{},
		&model.ReturnRequest{},
		&model.Review{},
		&model.Wishlist{},
		&model.NewsletterSubscriber{},
		&model.PromoCode{},
		&model.Page{},
		&model.Site{},
		&model.Settings{},
		&model.DeliveryOption{},
		&model.ImportJob{},
		&model.AuditLog{},
	}
	if err := db.AutoMigrate(models...); err != nil {
		return err
	}
	return nil
}

// EnsureSiteSingleton creates Site with ID=1 if not exists.
func EnsureSiteSingleton(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.Site{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	site := &model.Site{ID: 1, Name: "GoShop"}
	if err := db.Create(site).Error; err != nil {
		return err
	}
	log.Println("created Site singleton (id=1)")
	return nil
}

// EnsureSettingsDefaults creates default settings if missing.
func EnsureSettingsDefaults(db *gorm.DB) error {
	var s model.Settings
	err := db.Where("key = ?", "currency").First(&s).Error
	if err == nil {
		return nil // already exists
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}
	return db.Create(&model.Settings{Key: "currency", Value: "RUB"}).Error
}

// Ping checks DB connectivity.
func Ping(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}
