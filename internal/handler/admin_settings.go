package handler

import (
	"net/http"
	"strconv"

	"goshop_server/internal/model"
	"goshop_server/internal/repository"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// AdminSiteGet returns site singleton.
func AdminSiteGet(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewSiteRepository(db)
	site, err := repo.GetSingleton()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load"})
		return
	}
	c.JSON(http.StatusOK, site)
}

// AdminSiteUpdate updates site singleton.
func AdminSiteUpdate(c *gin.Context) {
	var body model.Site
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewSiteRepository(db)
	existing, err := repo.GetSingleton()
	if err != nil || existing.ID == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "site not found"})
		return
	}
	body.ID = existing.ID
	body.CreatedAt = existing.CreatedAt
	if err := db.Save(&body).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update"})
		return
	}
	c.JSON(http.StatusOK, body)
}

// AdminSettingsList returns all settings (or by keys).
func AdminSettingsList(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var list []model.Settings
	err := db.Order("key").Find(&list).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list"})
		return
	}
	c.JSON(http.StatusOK, list)
}

// AdminSettingsSet sets a setting by key (body: { "key": "...", "value": "..." }).
func AdminSettingsSet(c *gin.Context) {
	var body struct {
		Key   string `json:"key" binding:"required"`
		Value string `json:"value"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	var s model.Settings
	err := db.Where("key = ?", body.Key).First(&s).Error
	if err == gorm.ErrRecordNotFound {
		s.Key = body.Key
		s.Value = body.Value
		if err := db.Create(&s).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create"})
			return
		}
		c.JSON(http.StatusCreated, s)
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update"})
		return
	}
	s.Value = body.Value
	if err := db.Save(&s).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update"})
		return
	}
	c.JSON(http.StatusOK, s)
}

// AdminDeliveryOptionsList returns all delivery options.
func AdminDeliveryOptionsList(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var list []model.DeliveryOption
	if err := db.Order("sort_order, id").Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list"})
		return
	}
	c.JSON(http.StatusOK, list)
}

// AdminDeliveryOptionCreate creates delivery option.
func AdminDeliveryOptionCreate(c *gin.Context) {
	var body model.DeliveryOption
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	if err := db.Create(&body).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create"})
		return
	}
	c.JSON(http.StatusCreated, body)
}

// AdminDeliveryOptionUpdate updates delivery option.
func AdminDeliveryOptionUpdate(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body model.DeliveryOption
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	var existing model.DeliveryOption
	if err := db.First(&existing, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	body.ID = existing.ID
	body.CreatedAt = existing.CreatedAt
	if err := db.Save(&body).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update"})
		return
	}
	c.JSON(http.StatusOK, body)
}

// AdminDeliveryOptionDelete deletes delivery option.
func AdminDeliveryOptionDelete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	if err := db.Delete(&model.DeliveryOption{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// AdminPagesList returns all pages.
func AdminPagesList(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewPageRepository(db)
	list, err := repo.ListAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list"})
		return
	}
	c.JSON(http.StatusOK, list)
}

// AdminPageCreate creates page.
func AdminPageCreate(c *gin.Context) {
	var body model.Page
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	if err := repository.NewPageRepository(db).Create(&body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create"})
		return
	}
	c.JSON(http.StatusCreated, body)
}

// AdminPageUpdate updates page.
func AdminPageUpdate(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body model.Page
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewPageRepository(db)
	existing, err := repo.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	body.ID = existing.ID
	body.CreatedAt = existing.CreatedAt
	if err := repo.Update(&body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update"})
		return
	}
	c.JSON(http.StatusOK, body)
}

// AdminPageDelete deletes page.
func AdminPageDelete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	if err := repository.NewPageRepository(db).Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// AdminPromoCodesList returns all promo codes.
func AdminPromoCodesList(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewPromoCodeRepository(db)
	list, err := repo.ListAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list"})
		return
	}
	c.JSON(http.StatusOK, list)
}

// AdminPromoCodeCreate creates promo code.
func AdminPromoCodeCreate(c *gin.Context) {
	var body model.PromoCode
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	if err := repository.NewPromoCodeRepository(db).Create(&body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create"})
		return
	}
	c.JSON(http.StatusCreated, body)
}

// AdminPromoCodeUpdate updates promo code.
func AdminPromoCodeUpdate(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body model.PromoCode
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	repo := repository.NewPromoCodeRepository(db)
	existing, err := repo.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	body.ID = existing.ID
	body.CreatedAt = existing.CreatedAt
	if err := repo.Update(&body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update"})
		return
	}
	c.JSON(http.StatusOK, body)
}

// AdminPromoCodeDelete deletes promo code.
func AdminPromoCodeDelete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	if err := repository.NewPromoCodeRepository(db).Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
