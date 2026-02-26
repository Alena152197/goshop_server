package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// ImportJob format.
const (
	ImportFormatXLS  = "xls"
	ImportFormatXLSX = "xlsx"
	ImportFormatCSV  = "csv"
)

// ImportJob status.
const (
	ImportJobProcessing = "processing"
	ImportJobCompleted  = "completed"
	ImportJobFailed     = "failed"
)

// ImportJobError one row error.
type ImportJobError struct {
	Row     int    `json:"row"`
	Message string `json:"message"`
}

// ImportJobErrors slice for JSON storage.
type ImportJobErrors []ImportJobError

func (e ImportJobErrors) Value() (driver.Value, error) { return json.Marshal(e) }
func (e *ImportJobErrors) Scan(value interface{}) error {
	if value == nil {
		*e = nil
		return nil
	}
	b, ok := value.([]byte)
	if !ok {
		return errors.New("invalid type for ImportJobErrors")
	}
	return json.Unmarshal(b, e)
}

// ImportJob result of one import run.
type ImportJob struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	UserID       *uint          `gorm:"index" json:"userId"`
	Filename     string         `gorm:"not null" json:"filename"`
	Format       string         `gorm:"not null" json:"format"`
	TotalRows    int            `gorm:"not null" json:"totalRows"`
	CreatedCount int            `json:"createdCount"`
	UpdatedCount int            `json:"updatedCount"`
	ErrorCount   int            `json:"errorCount"`
	Errors       ImportJobErrors `gorm:"type:jsonb" json:"errors"`
	Status       string         `gorm:"not null" json:"status"`
	CreatedAt    time.Time      `json:"createdAt"`
}

// TableName for ImportJob.
func (ImportJob) TableName() string { return "import_jobs" }

// AuditLog action types.
const (
	AuditActionCreate = "create"
	AuditActionUpdate = "update"
	AuditActionDelete = "delete"
)

// AuditLog admin action log.
type AuditLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     *uint     `json:"userId"`
	EntityType string    `gorm:"not null" json:"entityType"`
	EntityID   uint      `gorm:"not null" json:"entityId"`
	Action     string    `gorm:"not null" json:"action"`
	Changes    JSONMap   `gorm:"type:jsonb" json:"changes"`
	IP         string    `json:"ip"`
	CreatedAt  time.Time `json:"createdAt"`
}

// TableName for AuditLog.
func (AuditLog) TableName() string { return "audit_logs" }
