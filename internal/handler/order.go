package handler

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"goshop_server/internal/audit"
	"goshop_server/internal/model"
	"goshop_server/internal/notify"
	"goshop_server/internal/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// OrderNotifier holds email/Telegram senders and store contact for new order notifications.
type OrderNotifier struct {
	ContactEmail string
	Email        *notify.EmailSender
	Telegram     *notify.TelegramSender
}

// CreateOrderRequest item.
type CreateOrderItemRequest struct {
	ProductID        uint   `json:"productId" binding:"required"`
	ProductVariantID *uint  `json:"productVariantId"`
	Quantity        int    `json:"quantity" binding:"required,min=1"`
}

// CreateOrderRequest body.
type CreateOrderRequest struct {
	Items             []CreateOrderItemRequest `json:"items" binding:"required,min=1"`
	ShippingAddress   map[string]interface{}   `json:"shippingAddress" binding:"required"`
	DeliveryOptionID uint                     `json:"deliveryOptionId" binding:"required"`
	ClientComment     string                   `json:"clientComment"`
	// Guest (when not authenticated)
	GuestEmail string `json:"guestEmail"`
	GuestPhone string `json:"guestPhone"`
}

// CreateOrder creates order, then notifies store (email/Telegram).
func CreateOrder(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	userID, _ := c.Get("userId") // may be nil if not auth
	var uid *uint
	if userID != nil {
		u := userID.(uint)
		uid = &u
	}
	if uid == nil {
		req.GuestEmail = strings.TrimSpace(req.GuestEmail)
		req.GuestPhone = strings.TrimSpace(req.GuestPhone)
		if req.GuestEmail == "" || req.GuestPhone == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "guestEmail and guestPhone required for guest order"})
			return
		}
	}

	// Resolve delivery option
	deliveryRepo := repository.NewDeliveryOptionRepository(db)
	delivery, err := deliveryRepo.GetByID(req.DeliveryOptionID)
	if err != nil || delivery.ID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid deliveryOptionId"})
		return
	}

	var orderItems []model.OrderItem
	var total float64
	var itemsSummary strings.Builder
	for _, it := range req.Items {
		price := 0.0
		if it.ProductVariantID != nil {
			var v model.ProductVariant
			if err := db.Where("id = ? AND product_id = ?", *it.ProductVariantID, it.ProductID).First(&v).Error; err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product or variant"})
				return
			}
			price = v.Price
			if v.DiscountPrice != nil && *v.DiscountPrice > 0 {
				price = *v.DiscountPrice
			}
			stock := v.StockQuantity
			if it.Quantity > stock {
				c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("insufficient stock for variant (available %d)", stock)})
				return
			}
		} else {
			var p model.Product
			if err := db.First(&p, it.ProductID).Error; err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product"})
				return
			}
			price = p.Price
			if p.DiscountPrice > 0 {
				price = p.DiscountPrice
			}
			if it.Quantity > p.StockQuantity {
				c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("insufficient stock (available %d)", p.StockQuantity)})
				return
			}
		}
		sub := price * float64(it.Quantity)
		total += sub
		orderItems = append(orderItems, model.OrderItem{
			ProductID:        it.ProductID,
			ProductVariantID: it.ProductVariantID,
			Quantity:         it.Quantity,
			Price:            price,
		})
		itemsSummary.WriteString(fmt.Sprintf("- %d x %.2f = %.2f\n", it.Quantity, price, sub))
	}
	total += delivery.Price

	guestToken := ""
	if uid == nil {
		b := make([]byte, 16)
		rand.Read(b)
		guestToken = hex.EncodeToString(b)
	}

	order := &model.Order{
		UserID:            uid,
		GuestEmail:        req.GuestEmail,
		GuestPhone:        req.GuestPhone,
		GuestToken:        guestToken,
		Status:            model.OrderStatusPending,
		TotalAmount:       total,
		DeliveryOptionID:  &delivery.ID,
		DeliveryPrice:     delivery.Price,
		DeliveryDaysMin:   delivery.DaysMin,
		DeliveryDaysMax:   delivery.DaysMax,
		ShippingAddress:   model.JSONMap(req.ShippingAddress),
		ClientComment:     req.ClientComment,
	}
	orderRepo := repository.NewOrderRepository(db)
	if err := orderRepo.Create(order, orderItems); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create order"})
		return
	}

	// Notify store: email + Telegram
	payload := notify.OrderPayload{
		OrderID:       order.ID,
		TotalAmount:   total,
		GuestEmail:    order.GuestEmail,
		GuestPhone:    order.GuestPhone,
		ShippingAddr:  fmt.Sprintf("%v", req.ShippingAddress),
		ClientComment: order.ClientComment,
		ItemsSummary:  itemsSummary.String(),
		CreatedAt:     order.CreatedAt,
	}
	notifier := c.MustGet("orderNotifier").(*OrderNotifier)
	if notifier.ContactEmail != "" && notifier.Email != nil {
		_ = notifier.Email.Send(notifier.ContactEmail, fmt.Sprintf("Новый заказ #%d", order.ID), notify.FormatOrderEmailBody(payload))
	}
	if notifier.Telegram != nil {
		_ = notifier.Telegram.Send(notify.FormatOrderTelegramBody(payload))
	}

	resp := gin.H{"order": order, "orderId": order.ID}
	if guestToken != "" {
		resp["guestToken"] = guestToken
	}
	c.JSON(http.StatusCreated, resp)
}

// GetOrder returns order by id (own order or guest with token, or admin/manager).
func GetOrder(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	orderRepo := repository.NewOrderRepository(db)
	var uid *uint
	if userID, ok := c.Get("userId"); ok {
		u := userID.(uint)
		uid = &u
	}
	role, _ := c.Get("role")
	guestToken := c.Query("token")
	o, err := orderRepo.GetByID(uint(id))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load"})
		return
	}
	// Access: own order, guest with token, or admin/manager
	if uid != nil && o.UserID != nil && *o.UserID == *uid {
		c.JSON(http.StatusOK, o)
		return
	}
	if o.UserID == nil && guestToken != "" && o.GuestToken == guestToken {
		c.JSON(http.StatusOK, o)
		return
	}
	if role == model.RoleAdmin || role == model.RoleManager {
		c.JSON(http.StatusOK, o)
		return
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
}

// ListOrders returns orders for current user.
func ListOrders(c *gin.Context) {
	userID := c.MustGet("userId").(uint)
	db := c.MustGet("db").(*gorm.DB)
	orderRepo := repository.NewOrderRepository(db)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	list, total, err := orderRepo.ListByUser(userID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": list, "total": total})
}

// AdminOrdersList returns all orders with pagination (admin/manager).
func AdminOrdersList(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	repo := repository.NewOrderRepository(db)
	list, total, err := repo.ListAll(limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load orders"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": list, "total": total})
}

// UpdateOrderStatus (admin/manager) updates order status.
func UpdateOrderStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	valid := map[string]bool{
		model.OrderStatusPending: true, model.OrderStatusPaid: true,
		model.OrderStatusProcessing: true, model.OrderStatusShipped: true,
		model.OrderStatusDelivered: true, model.OrderStatusCancelled: true,
	}
	if !valid[body.Status] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	orderRepo := repository.NewOrderRepository(db)
	var uid *uint
	if userID, ok := c.Get("userId"); ok {
		u := userID.(uint)
		uid = &u
	}
	if err := orderRepo.UpdateStatus(uint(id), body.Status, uid); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update"})
		return
	}
	_ = audit.Log(db, uid, "Order", uint(id), model.AuditActionUpdate, model.JSONMap{"status": body.Status}, c.ClientIP())
	o, _ := orderRepo.GetByID(uint(id))
	c.JSON(http.StatusOK, o)
}

var _ = time.Time{}
