package handler

import (
	"net/http"
	"strconv"
	"time"

	"goshop_server/internal/model"
	"goshop_server/internal/payment"
	"goshop_server/internal/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// YooKassaCreatePayment creates payment in YooKassa for order and returns confirmation_url.
func YooKassaCreatePayment(c *gin.Context) {
	orderIDStr := c.Param("id")
	orderID, err := strconv.ParseUint(orderIDStr, 10, 32)
	if err != nil || orderID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	orderRepo := repository.NewOrderRepository(db)
	o, err := orderRepo.GetByID(uint(orderID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}
	if o.Status != model.OrderStatusPending {
		c.JSON(http.StatusBadRequest, gin.H{"error": "order already paid or processed"})
		return
	}
	yc, ok := c.Get("yookassaClient")
	if !ok || yc == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "payment not configured"})
		return
	}
	client := yc.(*payment.Client)
	returnURL, _ := c.Get("yookassaReturnURL")
	returnURLStr := ""
	if s, ok := returnURL.(string); ok {
		returnURLStr = s
	}
	amountCents := int64(o.TotalAmount * 100)
	paymentID, confirmationURL, err := client.CreatePayment(amountCents, o.ID, "Order #"+strconv.FormatUint(orderID, 10), returnURLStr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create payment"})
		return
	}
	// Save Payment record
	if err := db.Create(&model.Payment{
		OrderID:    o.ID,
		ExternalID: paymentID,
		Amount:     o.TotalAmount,
		Status:     model.PaymentStatusPending,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save payment"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"paymentId": paymentID, "confirmationUrl": confirmationURL})
}

// YooKassaWebhook handles notification from YooKassa (payment.succeeded).
func YooKassaWebhook(c *gin.Context) {
	var notif struct {
		Type string `json:"type"`
		Event string `json:"event"`
		Object struct {
			ID     string `json:"id"`
			Status string `json:"status"`
			Metadata struct {
				OrderID string `json:"order_id"`
			} `json:"metadata"`
		} `json:"object"`
	}
	if err := c.ShouldBindJSON(&notif); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if notif.Object.Status != "succeeded" {
		c.JSON(http.StatusOK, gin.H{"ok": true})
		return
	}
	orderID, _ := strconv.ParseUint(notif.Object.Metadata.OrderID, 10, 32)
	if orderID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing order_id"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	var order model.Order
	if err := db.First(&order, orderID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}
	if order.Status == model.OrderStatusPaid {
		c.JSON(http.StatusOK, gin.H{"ok": true})
		return
	}
	// Update Payment
	db.Model(&model.Payment{}).Where("order_id = ? AND external_id = ?", orderID, notif.Object.ID).Update("status", model.PaymentStatusSucceeded)
	// Update Order: paid, paidAt
	// Deduct stock for each OrderItem
	var items []model.OrderItem
	db.Where("order_id = ?", orderID).Find(&items)
	for _, it := range items {
		if it.ProductVariantID != nil {
			db.Exec("UPDATE product_variants SET stock_quantity = stock_quantity - ? WHERE id = ?", it.Quantity, *it.ProductVariantID)
		} else {
			db.Exec("UPDATE products SET stock_quantity = stock_quantity - ? WHERE id = ?", it.Quantity, it.ProductID)
		}
	}
	db.Model(&model.Product{}).Where("stock_quantity <= 0").Update("in_stock", false)
	paidAt := time.Now()
	db.Model(&order).Updates(map[string]interface{}{
		"status":  model.OrderStatusPaid,
		"paid_at": &paidAt,
	})
	// OrderStatusHistory
	db.Create(&model.OrderStatusHistory{OrderID: order.ID, Status: model.OrderStatusPaid})
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
