package handler

import (
	"net/http"
	"regexp"

	"goshop_server/internal/model"
	"goshop_server/pkg/jwt"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

// RegisterRequest body.
type RegisterRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
}

// LoginRequest body.
type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse with access token.
type AuthResponse struct {
	AccessToken string       `json:"accessToken"`
	User        *UserProfile `json:"user,omitempty"`
}

// UserProfile for /api/me and auth response.
type UserProfile struct {
	ID        uint    `json:"id"`
	Email     *string `json:"email,omitempty"`
	Name      string  `json:"name"`
	Role      string  `json:"role"`
	Avatar    string  `json:"avatar,omitempty"`
	Phone     string  `json:"phone,omitempty"`
	City      string  `json:"city,omitempty"`
}

// Register creates a new user (role user).
func Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	if !emailRegex.MatchString(req.Email) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid email format"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	// check unique email
	var n int64
	if err := db.Model(&model.User{}).Where("email = ?", req.Email).Count(&n).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	if n > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}
	email := req.Email
	u := &model.User{
		Role:     model.RoleUser,
		Email:    &email,
		Password: ptr(string(hash)),
	}
	if err := db.Create(u).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}
	secret := c.MustGet("jwtSecret").([]byte)
	tok, err := jwt.Generate(secret, u.ID, u.Role, req.Email, 0)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create token"})
		return
	}
	c.JSON(http.StatusCreated, AuthResponse{
		AccessToken: tok,
		User:        userToProfile(u),
	})
}

func ptr(s string) *string { return &s }

// Login returns access token.
func Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	var u model.User
	if err := db.Where("email = ?", req.Email).First(&u).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}
	if u.Password == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(*u.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}
	if u.IsBlocked {
		c.JSON(http.StatusForbidden, gin.H{"error": "account blocked"})
		return
	}
	email := ""
	if u.Email != nil {
		email = *u.Email
	}
	secret := c.MustGet("jwtSecret").([]byte)
	tok, err := jwt.Generate(secret, u.ID, u.Role, email, 0)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create token"})
		return
	}
	c.JSON(http.StatusOK, AuthResponse{
		AccessToken: tok,
		User:        userToProfile(&u),
	})
}

// Me returns current user profile (requires auth middleware).
func Me(c *gin.Context) {
	userID, _ := c.Get("userId")
	id := userID.(uint)
	db := c.MustGet("db").(*gorm.DB)
	var u model.User
	if err := db.First(&u, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	c.JSON(http.StatusOK, userToProfile(&u))
}

func userToProfile(u *model.User) *UserProfile {
	p := &UserProfile{ID: u.ID, Name: u.Name, Role: u.Role, Avatar: u.Avatar, Phone: u.Phone, City: u.City}
	if u.Email != nil {
		p.Email = u.Email
	}
	return p
}
