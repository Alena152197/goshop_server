package handler

import (
	"net/http"
	"path"
	"strings"

	"goshop_server/internal/model"
	"goshop_server/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ImportProducts handles multipart file upload (admin/manager).
func ImportProducts(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file required"})
		return
	}
	ext := strings.ToLower(path.Ext(file.Filename))
	format := ""
	switch ext {
	case ".csv":
		format = model.ImportFormatCSV
	case ".xlsx":
		format = model.ImportFormatXLSX
	case ".xls":
		format = model.ImportFormatXLS
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported format (use .csv, .xlsx)"})
		return
	}
	if format == model.ImportFormatXLS {
		c.JSON(http.StatusBadRequest, gin.H{"error": "xls not supported in MVP, use xlsx or csv"})
		return
	}
	f, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open file"})
		return
	}
	defer f.Close()
	db := c.MustGet("db").(*gorm.DB)
	var userID *uint
	if uid, ok := c.Get("userId"); ok {
		u := uid.(uint)
		userID = &u
	}
	result, err := service.RunImport(db, userID, file.Filename, format, f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	job := &model.ImportJob{
		UserID:       userID,
		Filename:     file.Filename,
		Format:       format,
		TotalRows:    result.TotalRows,
		CreatedCount: result.CreatedCount,
		UpdatedCount: result.UpdatedCount,
		ErrorCount:   result.ErrorCount,
		Errors:       result.Errors,
		Status:       result.Status,
	}
	if err := db.Create(job).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save import job"})
		return
	}
	c.JSON(http.StatusOK, job)
}
