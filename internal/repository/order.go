package repository

import (
	"goshop_server/internal/model"

	"gorm.io/gorm"
)

// OrderRepository for Order CRUD.
type OrderRepository struct {
	db *gorm.DB
}

// NewOrderRepository returns OrderRepository.
func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

// Create order with items and initial status history.
func (r *OrderRepository) Create(order *model.Order, items []model.OrderItem) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return err
		}
		for i := range items {
			items[i].OrderID = order.ID
			if err := tx.Create(&items[i]).Error; err != nil {
				return err
			}
		}
		hist := model.OrderStatusHistory{OrderID: order.ID, Status: order.Status}
		return tx.Create(&hist).Error
	})
}

// GetByID returns order with items.
func (r *OrderRepository) GetByID(id uint) (*model.Order, error) {
	var o model.Order
	err := r.db.Preload("OrderItems").Preload("OrderItems.Product").First(&o, id).Error
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// GetByIDAndUser returns order if it belongs to user (or user is nil for guest).
func (r *OrderRepository) GetByIDAndUser(id uint, userID *uint, guestToken string) (*model.Order, error) {
	o, err := r.GetByID(id)
	if err != nil {
		return nil, err
	}
	if userID != nil && o.UserID != nil && *o.UserID == *userID {
		return o, nil
	}
	if o.UserID == nil && guestToken != "" && o.GuestToken == guestToken {
		return o, nil
	}
	return nil, gorm.ErrRecordNotFound
}

// UpdateStatus sets status and appends OrderStatusHistory.
func (r *OrderRepository) UpdateStatus(id uint, status string, userID *uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Order{}).Where("id = ?", id).Update("status", status).Error; err != nil {
			return err
		}
		hist := model.OrderStatusHistory{OrderID: id, Status: status, UserID: userID}
		return tx.Create(&hist).Error
	})
}

// ListByUser returns orders for user.
func (r *OrderRepository) ListByUser(userID uint, limit, offset int) ([]model.Order, int64, error) {
	var total int64
	q := r.db.Model(&model.Order{}).Where("user_id = ?", userID)
	q.Count(&total)
	var list []model.Order
	err := q.Preload("OrderItems").Order("created_at DESC").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

// ListAll returns all orders (admin).
func (r *OrderRepository) ListAll(limit, offset int) ([]model.Order, int64, error) {
	var total int64
	r.db.Model(&model.Order{}).Count(&total)
	var list []model.Order
	err := r.db.Preload("OrderItems").Order("created_at DESC").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}