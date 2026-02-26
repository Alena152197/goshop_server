package audit

import (
	"goshop_server/internal/model"

	"gorm.io/gorm"
)

// Log writes an audit log entry.
func Log(db *gorm.DB, userID *uint, entityType string, entityID uint, action string, changes model.JSONMap, ip string) error {
	return db.Create(&model.AuditLog{
		UserID:     userID,
		EntityType: entityType,
		EntityID:   entityID,
		Action:     action,
		Changes:    changes,
		IP:         ip,
	}).Error
}
