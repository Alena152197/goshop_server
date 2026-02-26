package repository

import (
	"goshop_server/internal/model"

	"gorm.io/gorm"
)

// SettingsRepository for key-value settings.
type SettingsRepository struct {
	db *gorm.DB
}

// NewSettingsRepository returns SettingsRepository.
func NewSettingsRepository(db *gorm.DB) *SettingsRepository {
	return &SettingsRepository{db: db}
}

// GetByKey returns value for key or empty string.
func (r *SettingsRepository) GetByKey(key string) (string, error) {
	var s model.Settings
	err := r.db.Where("key = ?", key).First(&s).Error
	if err != nil {
		return "", err
	}
	return s.Value, nil
}

// GetByKeys returns map of key -> value for given keys.
func (r *SettingsRepository) GetByKeys(keys []string) (map[string]string, error) {
	var list []model.Settings
	if err := r.db.Where("key IN ?", keys).Find(&list).Error; err != nil {
		return nil, err
	}
	out := make(map[string]string)
	for _, s := range list {
		out[s.Key] = s.Value
	}
	return out, nil
}
