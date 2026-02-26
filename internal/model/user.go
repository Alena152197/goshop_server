package model

import (
	"time"

	"gorm.io/gorm"
)

// User role constants.
const (
	RoleUser    = "user"
	RoleManager = "manager"
	RoleAdmin   = "admin"
)

// User profile and auth (email/password and OAuth).
type User struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	Role          string         `gorm:"default:user" json:"role"`
	Email         *string        `gorm:"uniqueIndex" json:"email"`
	EmailVerified *time.Time     `json:"emailVerified,omitempty"`
	Phone         string         `json:"phone"`
	City          string         `json:"city"`
	Name          string         `json:"name"`
	Avatar        string         `json:"avatar"`
	Password      *string        `json:"-"`
	IsBlocked     bool           `gorm:"default:false" json:"isBlocked"`
	BlockedAt     *time.Time     `json:"blockedAt,omitempty"`
	BlockReason   string         `json:"blockReason"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	Orders             []Order              `gorm:"foreignKey:UserID" json:"-"`
	AssignedOrders     []Order              `gorm:"foreignKey:AssignedToID" json:"-"`
	Reviews            []Review              `gorm:"foreignKey:UserID" json:"-"`
	Wishlists          []Wishlist           `gorm:"foreignKey:UserID" json:"-"`
	StockAlerts         []StockAlert         `gorm:"foreignKey:UserID" json:"-"`
	ReturnRequests      []ReturnRequest      `gorm:"foreignKey:UserID" json:"-"`
	Cart                *Cart                `gorm:"foreignKey:UserID" json:"-"`
	UserAddresses      []UserAddress        `gorm:"foreignKey:UserID" json:"-"`
	RefreshTokens       []RefreshToken      `gorm:"foreignKey:UserID" json:"-"`
	PasswordResetTokens []PasswordResetToken `gorm:"foreignKey:UserID" json:"-"`
	Accounts            []Account            `gorm:"foreignKey:UserID" json:"-"`
	AuditLogs           []AuditLog           `gorm:"foreignKey:UserID" json:"-"`
	OrderStatusHistory  []OrderStatusHistory `gorm:"foreignKey:UserID" json:"-"`
}

// TableName for User.
func (User) TableName() string { return "users" }

// RefreshToken for JWT refresh.
type RefreshToken struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null" json:"userId"`
	Token     string    `gorm:"uniqueIndex;not null" json:"-"`
	ExpiresAt time.Time `gorm:"not null" json:"expiresAt"`
	CreatedAt time.Time `json:"createdAt"`

	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
}

// TableName for RefreshToken.
func (RefreshToken) TableName() string { return "refresh_tokens" }

// PasswordResetToken for "forgot password" flow.
type PasswordResetToken struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null" json:"userId"`
	Token     string    `gorm:"uniqueIndex;not null" json:"-"`
	ExpiresAt time.Time `gorm:"not null" json:"expiresAt"`
	CreatedAt time.Time `json:"createdAt"`

	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
}

// TableName for PasswordResetToken.
func (PasswordResetToken) TableName() string { return "password_reset_tokens" }

// Account OAuth link (e.g. Yandex).
type Account struct {
	ID                uint       `gorm:"primaryKey" json:"id"`
	UserID            uint       `gorm:"not null" json:"userId"`
	Provider          string     `gorm:"not null" json:"provider"`
	ProviderAccountID string     `gorm:"not null" json:"providerAccountId"`
	AccessToken       string     `json:"-"`
	RefreshToken      string     `json:"-"`
	ExpiresAt         *time.Time `json:"expiresAt"`
	CreatedAt         time.Time  `json:"createdAt"`
	UpdatedAt         time.Time  `json:"updatedAt"`

	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
}

// TableName for Account.
func (Account) TableName() string { return "accounts" }
