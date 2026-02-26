package repository

import (
	"goshop_server/internal/model"

	"gorm.io/gorm"
)

// UserRepository for User CRUD.
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository returns UserRepository.
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create user.
func (r *UserRepository) Create(u *model.User) error {
	return r.db.Create(u).Error
}

// GetByID returns user by id.
func (r *UserRepository) GetByID(id uint) (*model.User, error) {
	var u model.User
	err := r.db.First(&u, id).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// GetByEmail returns user by email (first match).
func (r *UserRepository) GetByEmail(email string) (*model.User, error) {
	var u model.User
	err := r.db.Where("email = ?", email).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// ExistsByEmail returns true if email is taken.
func (r *UserRepository) ExistsByEmail(email string) (bool, error) {
	var n int64
	err := r.db.Model(&model.User{}).Where("email = ?", email).Count(&n).Error
	return n > 0, err
}
