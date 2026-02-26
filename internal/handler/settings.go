package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SettingsGet returns public settings by keys (e.g. currency).
// Query: keys=currency,min_order_amount or single key.
func SettingsGet(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	keys := c.QueryArray("keys")
	if len(keys) == 0 {
		keys = []string{"currency"}
	}
	type row struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	var list []row
	if err := db.Table("settings").Where("key IN ?", keys).Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load settings"})
		return
	}
	out := make(map[string]string)
	for _, r := range list {
		out[r.Key] = r.Value
	}
	c.JSON(http.StatusOK, out)
}
