package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SiteGet returns the site singleton for header, footer, SEO.
func SiteGet(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var site struct {
		ID               uint   `json:"id"`
		Name             string `json:"name"`
		Tagline          string `json:"tagline"`
		MetaTitle        string `json:"metaTitle"`
		MetaDescription  string `json:"metaDescription"`
		Logo             string `json:"logo"`
		Favicon          string `json:"favicon"`
		OgImage          string `json:"ogImage"`
		ContactEmail     string `json:"contactEmail"`
		ContactPhone     string `json:"contactPhone"`
		Address          string `json:"address"`
	}
	const table = "sites"
	err := db.Table(table).Limit(1).Scan(&site).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load site"})
		return
	}
	if site.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "site not configured"})
		return
	}
	c.JSON(http.StatusOK, site)
}
