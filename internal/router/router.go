package router

import (
	"goshop_server/internal/handler"
	"goshop_server/internal/middleware"
	"goshop_server/internal/model"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"

	_ "goshop_server/api/docs"
)

// Deps holds dependencies for routes (DB, services). Filled in later stages.
type Deps struct {
	DB                  *gorm.DB
	JWTSecret           []byte
	OrderNotifier       *handler.OrderNotifier
	ForgotPasswordEmail interface{}
	AppURL              string
	YooKassaClient      interface{} // *payment.Client
	YooKassaReturnURL   string
}

// Setup registers all routes. Extended in subsequent stages.
func Setup(r *gin.Engine, d *Deps) {
	if d == nil || d.DB == nil {
		return
	}
	r.Use(middleware.DBMiddleware(d.DB))
	if len(d.JWTSecret) > 0 {
		r.Use(middleware.JWTSecretMiddleware(d.JWTSecret))
	}
	r.Use(appURLMiddleware(d.AppURL))
	r.Use(forgotPasswordEmailMiddleware(d.ForgotPasswordEmail))
	r.Use(yookassaMiddleware(d.YooKassaClient, d.YooKassaReturnURL))

	// Webhook (no auth, called by YooKassa)
	r.POST("/api/webhooks/yookassa", handler.YooKassaWebhook)

	// Public API (no auth)
	r.GET("/api/site", handler.SiteGet)
	r.GET("/api/settings", handler.SettingsGet)
	r.GET("/api/categories", handler.CategoriesList)
	r.GET("/api/products", handler.ProductsList)
	r.GET("/api/products/:slug/reviews", handler.ProductReviewsList)
	r.GET("/api/products/:slug", handler.ProductBySlug)
	r.GET("/api/delivery-options", handler.DeliveryOptionsList)
	r.GET("/api/pages/:slug", handler.PageBySlug)
	r.POST("/api/auth/forgot-password", handler.ForgotPassword)
	r.POST("/api/auth/reset-password", handler.ResetPassword)

	// Orders: create (optional auth for guest), get/list (auth or guest token)
	ordersNoAuth := r.Group("/api")
	ordersNoAuth.Use(middleware.OptionalAuth(d.JWTSecret))
	orderNotifier := d.OrderNotifier
	if orderNotifier == nil {
		orderNotifier = &handler.OrderNotifier{}
	}
	ordersNoAuth.Use(orderNotifierMiddleware(orderNotifier))
	ordersNoAuth.POST("/orders", handler.CreateOrder)
	ordersNoAuth.GET("/orders/:id", handler.GetOrder) // guest: ?token=... ; auth: own or admin

	// Auth: register, login
	r.POST("/api/auth/register", handler.Register)
	r.POST("/api/auth/login", handler.Login)

	// Protected (auth required)
	auth := r.Group("/api")
	auth.Use(middleware.AuthRequired(d.JWTSecret))
	{
		auth.GET("/me", handler.Me)
		auth.GET("/cart", handler.CartGet)
		auth.POST("/cart/items", handler.CartAdd)
		auth.PATCH("/cart/items/:itemId", handler.CartUpdateQuantity)
		auth.DELETE("/cart/items/:itemId", handler.CartDeleteItem)
		auth.GET("/orders", handler.ListOrders)
		// GET /api/orders/:id зарегистрирован выше в ordersNoAuth (OptionalAuth): гость по ?token=, авторизованный — по JWT
		auth.POST("/products/:slug/reviews", handler.CreateReview)
		auth.GET("/wishlist", handler.WishlistGet)
		auth.POST("/wishlist/:productId", handler.WishlistAdd)
		auth.DELETE("/wishlist/:productId", handler.WishlistRemove)
		auth.POST("/orders/:id/pay", handler.YooKassaCreatePayment)
	}

	// Admin (auth + role admin or manager)
	admin := r.Group("/api/admin")
	admin.Use(middleware.AuthRequired(d.JWTSecret))
	admin.Use(middleware.RequireRole(model.RoleAdmin, model.RoleManager))
	{
		admin.GET("/categories", handler.AdminCategoriesList)
		admin.POST("/categories", handler.AdminCategoryCreate)
		admin.PUT("/categories/:id", handler.AdminCategoryUpdate)
		admin.DELETE("/categories/:id", handler.AdminCategoryDelete)
		admin.GET("/brands", handler.AdminBrandsList)
		admin.POST("/brands", handler.AdminBrandCreate)
		admin.PUT("/brands/:id", handler.AdminBrandUpdate)
		admin.DELETE("/brands/:id", handler.AdminBrandDelete)
		admin.GET("/suppliers", handler.AdminSuppliersList)
		admin.POST("/suppliers", handler.AdminSupplierCreate)
		admin.PUT("/suppliers/:id", handler.AdminSupplierUpdate)
		admin.DELETE("/suppliers/:id", handler.AdminSupplierDelete)
		admin.GET("/products", handler.AdminProductsList)
		admin.GET("/products/:id", handler.AdminProductGet)
		admin.POST("/products", handler.AdminProductCreate)
		admin.PUT("/products/:id", handler.AdminProductUpdate)
		admin.DELETE("/products/:id", handler.AdminProductDelete)
		admin.GET("/orders", handler.AdminOrdersList)
		admin.PATCH("/orders/:id/status", handler.UpdateOrderStatus)
		admin.GET("/site", handler.AdminSiteGet)
		admin.PUT("/site", handler.AdminSiteUpdate)
		admin.GET("/settings", handler.AdminSettingsList)
		admin.POST("/settings", handler.AdminSettingsSet)
		admin.GET("/delivery-options", handler.AdminDeliveryOptionsList)
		admin.POST("/delivery-options", handler.AdminDeliveryOptionCreate)
		admin.PUT("/delivery-options/:id", handler.AdminDeliveryOptionUpdate)
		admin.DELETE("/delivery-options/:id", handler.AdminDeliveryOptionDelete)
		admin.GET("/pages", handler.AdminPagesList)
		admin.POST("/pages", handler.AdminPageCreate)
		admin.PUT("/pages/:id", handler.AdminPageUpdate)
		admin.DELETE("/pages/:id", handler.AdminPageDelete)
		admin.GET("/promo-codes", handler.AdminPromoCodesList)
		admin.POST("/promo-codes", handler.AdminPromoCodeCreate)
		admin.PUT("/promo-codes/:id", handler.AdminPromoCodeUpdate)
		admin.DELETE("/promo-codes/:id", handler.AdminPromoCodeDelete)
		admin.POST("/import/products", handler.ImportProducts)
		admin.GET("/reviews", handler.AdminReviewsList)
		admin.PATCH("/reviews/:id", handler.AdminReviewModerate)
	}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}

func orderNotifierMiddleware(n *handler.OrderNotifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("orderNotifier", n)
		c.Next()
	}
}

func appURLMiddleware(appURL string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("appURL", appURL)
		c.Next()
	}
}

func forgotPasswordEmailMiddleware(email interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("forgotPasswordEmail", email)
		c.Next()
	}
}

func yookassaMiddleware(client interface{}, returnURL string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("yookassaClient", client)
		c.Set("yookassaReturnURL", returnURL)
		c.Next()
	}
}
