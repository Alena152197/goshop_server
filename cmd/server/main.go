// @title           GoShop API
// @version         1.0
// @description     API MVP интернет-магазина GoShop.
// @host            localhost:8080
// @BasePath        /
// @schemes         http https
package main

import (
	"log"
	"net/http"

	"goshop_server/config"
	"goshop_server/internal/database"
	"goshop_server/internal/handler"
	"goshop_server/internal/middleware"
	"goshop_server/internal/notify"
	"goshop_server/internal/payment"
	"goshop_server/internal/repository"
	"goshop_server/internal/router"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("config load:", err)
	}

	db, err := database.Open(cfg.DSN)
	if err != nil {
		log.Fatal("database open:", err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatal("migrate:", err)
	}
	if err := database.EnsureSiteSingleton(db); err != nil {
		log.Fatal("ensure site:", err)
	}
	_ = database.EnsureSettingsDefaults(db)

	contactEmail := ""
	if site, _ := repository.NewSiteRepository(db).GetSingleton(); site != nil {
		contactEmail = site.ContactEmail
	}
	var emailSender *notify.EmailSender
	if cfg.SMTPHost != "" {
		emailSender = &notify.EmailSender{
			Host: cfg.SMTPHost, Port: cfg.SMTPPort,
			User: cfg.SMTPUser, Password: cfg.SMTPPassword,
			From: cfg.SMTPFrom,
		}
		if emailSender.From == "" {
			emailSender.From = cfg.SMTPUser
		}
	}
	var telegramSender *notify.TelegramSender
	if cfg.TelegramBotToken != "" && cfg.TelegramChatID != "" {
		telegramSender = &notify.TelegramSender{BotToken: cfg.TelegramBotToken, ChatID: cfg.TelegramChatID}
	}
	orderNotifier := &handler.OrderNotifier{Email: emailSender, Telegram: telegramSender, ContactEmail: contactEmail}

	if gin.Mode() == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	
	// CORS middleware - должен быть самым первым, до всех остальных
	r.Use(middleware.CORS())
	
	r.Use(gin.Recovery())
	r.Use(gin.Logger())

	var yookassaClient interface{}
	if cfg.YooKassaShopID != "" && cfg.YooKassaSecretKey != "" {
		yookassaClient = payment.NewClient(cfg.YooKassaShopID, cfg.YooKassaSecretKey)
	}
	deps := &router.Deps{
		DB:                  db,
		JWTSecret:           cfg.JWTSecret,
		OrderNotifier:       orderNotifier,
		ForgotPasswordEmail: emailSender,
		AppURL:              cfg.AppURL,
		YooKassaClient:      yookassaClient,
		YooKassaReturnURL:   cfg.YooKassaReturnURL,
	}
	router.Setup(r, deps)
	// Health after Setup so DB is in context if needed; health does not use DB
	r.GET("/api/health", handler.Health)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}
	log.Printf("server listening on :%s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal("listen:", err)
	}
}
