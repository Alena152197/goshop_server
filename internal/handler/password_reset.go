package handler

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"goshop_server/internal/model"
	"goshop_server/internal/notify"
	"goshop_server/internal/repository"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// ForgotPasswordRequest body.
type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required"`
}

// ForgotPassword creates token and sends email (no auth required).
func ForgotPassword(c *gin.Context) {
	var req ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	userRepo := repository.NewUserRepository(db)
	user, err := userRepo.GetByEmail(req.Email)
	if err != nil || user.ID == 0 {
		// Don't reveal if email exists
		c.JSON(http.StatusOK, gin.H{"message": "if the email exists, a reset link was sent"})
		return
	}
	if user.Password == nil {
		c.JSON(http.StatusOK, gin.H{"message": "if the email exists, a reset link was sent"})
		return
	}
	tokenBytes := make([]byte, 32)
	rand.Read(tokenBytes)
	token := hex.EncodeToString(tokenBytes)
	expiresAt := time.Now().Add(1 * time.Hour)
	t := &model.PasswordResetToken{UserID: user.ID, Token: token, ExpiresAt: expiresAt}
	if err := db.Create(t).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create token"})
		return
	}
	if emailSender, ok := c.Get("forgotPasswordEmail"); ok && emailSender != nil {
		if es, ok := emailSender.(*notify.EmailSender); ok && es != nil {
			appURL, _ := c.Get("appURL")
			appURLStr := "http://localhost:3000"
			if s, ok := appURL.(string); ok && s != "" {
				appURLStr = s
			}
			link := appURLStr + "/reset-password?token=" + token
			body := "To reset your password, open: " + link + "\n\nToken (if link doesn't work): " + token + "\n\nExpires in 1 hour."
			_ = es.Send(req.Email, "Password reset", body)
		}
	}
	c.JSON(http.StatusOK, gin.H{"message": "if the email exists, a reset link was sent"})
}

// ResetPasswordRequest body.
type ResetPasswordRequest struct {
	Token       string `json:"token" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=6"`
}

// ResetPassword sets new password from token.
func ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	var t model.PasswordResetToken
	if err := db.Where("token = ? AND expires_at > ?", req.Token, time.Now()).First(&t).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid or expired token"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash"})
		return
	}
	h := string(hash)
	if err := db.Model(&model.User{}).Where("id = ?", t.UserID).Update("password", h).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update"})
		return
	}
	db.Delete(&t)
	c.JSON(http.StatusOK, gin.H{"message": "password updated"})
}
