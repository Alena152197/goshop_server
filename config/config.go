package config

import (
	"os"
	"strconv"
)

// Config holds application configuration from environment.
type Config struct {
	Port      string
	DSN       string
	JWTSecret []byte
	// Notifications: new order to store
	SMTPHost     string // e.g. smtp.example.com
	SMTPPort     int    // e.g. 587
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string
	TelegramBotToken string
	TelegramChatID   string
	AppURL           string // e.g. https://myshop.com for password reset link
	// ЮKassa
	YooKassaShopID    string
	YooKassaSecretKey string
	YooKassaReturnURL string
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	_ = os.Setenv("TZ", "UTC")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=postgres dbname=goshop port=5432 sslmode=disable"
	}
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "goshop-default-secret-change-in-production"
	}
	smtpPort, _ := strconv.Atoi(os.Getenv("SMTP_PORT"))
	if smtpPort == 0 {
		smtpPort = 587
	}
	return &Config{
		Port:            port,
		DSN:             dsn,
		JWTSecret:       []byte(secret),
		SMTPHost:        os.Getenv("SMTP_HOST"),
		SMTPPort:        smtpPort,
		SMTPUser:        os.Getenv("SMTP_USER"),
		SMTPPassword:    os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:        os.Getenv("SMTP_FROM"),
		TelegramBotToken: os.Getenv("TELEGRAM_BOT_TOKEN"),
		TelegramChatID:   os.Getenv("TELEGRAM_CHAT_ID"),
		AppURL:            os.Getenv("APP_URL"),
		YooKassaShopID:    os.Getenv("YOOKASSA_SHOP_ID"),
		YooKassaSecretKey: os.Getenv("YOOKASSA_SECRET_KEY"),
		YooKassaReturnURL: os.Getenv("YOOKASSA_RETURN_URL"),
	}, nil
}

// PortInt returns port as int for Gin Run.
func (c *Config) PortInt() int {
	n, _ := strconv.Atoi(c.Port)
	if n <= 0 {
		return 8080
	}
	return n
}
