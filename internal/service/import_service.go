package service

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"goshop_server/internal/model"
	"goshop_server/internal/repository"

	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

// ImportResult for one import run.
type ImportResult struct {
	TotalRows    int
	CreatedCount int
	UpdatedCount int
	ErrorCount   int
	Errors       []model.ImportJobError
	Status       string
}

var slugRegex = regexp.MustCompile(`^[a-zA-Z0-9\-]+$`)

// RunImport processes file and returns ImportResult. Format: "csv", "xlsx", or "xls".
func RunImport(db *gorm.DB, userID *uint, filename, format string, r io.Reader) (*ImportResult, error) {
	res := &ImportResult{Status: model.ImportJobProcessing}
	rows, err := readRows(r, format)
	if err != nil {
		res.Status = model.ImportJobFailed
		res.Errors = append(res.Errors, model.ImportJobError{Row: 0, Message: err.Error()})
		return res, nil
	}
	if len(rows) < 2 {
		res.Status = model.ImportJobFailed
		res.Errors = append(res.Errors, model.ImportJobError{Row: 0, Message: "no data rows"})
		return res, nil
	}
	headers := rows[0]
	productRepo := repository.NewProductRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	for i := 1; i < len(rows); i++ {
		res.TotalRows++
		row := rows[i]
		rowNum := i + 1
		m := make(map[string]string)
		for j, h := range headers {
			if j < len(row) {
				m[strings.TrimSpace(strings.ToLower(h))] = strings.TrimSpace(row[j])
			}
		}
		sku := m["sku"]
		slug := m["slug"]
		if sku == "" && slug == "" {
			res.ErrorCount++
			res.Errors = append(res.Errors, model.ImportJobError{Row: rowNum, Message: "sku or slug required"})
			continue
		}
		title := m["title"]
		if title == "" {
			res.ErrorCount++
			res.Errors = append(res.Errors, model.ImportJobError{Row: rowNum, Message: "title required"})
			continue
		}
		priceStr := m["price"]
		price, err := strconv.ParseFloat(priceStr, 64)
		if err != nil || price < 0 {
			res.ErrorCount++
			res.Errors = append(res.Errors, model.ImportJobError{Row: rowNum, Message: "invalid price"})
			continue
		}
		if slug != "" && !slugRegex.MatchString(slug) {
			res.ErrorCount++
			res.Errors = append(res.Errors, model.ImportJobError{Row: rowNum, Message: "slug: only latin, digits, hyphen"})
			continue
		}
		if len(slug) > 200 {
			res.ErrorCount++
			res.Errors = append(res.Errors, model.ImportJobError{Row: rowNum, Message: "slug too long"})
			continue
		}
		var categoryID *uint
		if catSlug := m["category_slug"]; catSlug != "" {
			cat, err := categoryRepo.GetBySlug(catSlug)
			if err != nil || cat.ID == 0 {
				res.ErrorCount++
				res.Errors = append(res.Errors, model.ImportJobError{Row: rowNum, Message: "category not found: " + catSlug})
				continue
			}
			categoryID = &cat.ID
		} else if catIDStr := m["categoryid"]; catIDStr != "" {
			id, _ := strconv.ParseUint(catIDStr, 10, 32)
			if id > 0 {
				u := uint(id)
				categoryID = &u
			}
		}
		discountPrice := 0.0
		if s := m["discount_price"]; s != "" {
			discountPrice, _ = strconv.ParseFloat(s, 64)
		}
		stockQty := 0
		if s := m["stock_quantity"]; s != "" {
			stockQty, _ = strconv.Atoi(s)
			if stockQty < 0 {
				stockQty = 0
			}
		}
		inStock := stockQty > 0
		if s := m["in_stock"]; s != "" {
			inStock = strings.Contains(strings.ToLower(s), "true") || s == "1" || strings.ToLower(s) == "да" || s == "yes"
		}
		isPublished := true
		if s := m["is_published"]; s != "" {
			isPublished = strings.Contains(strings.ToLower(s), "true") || s == "1" || strings.ToLower(s) == "да"
		}
		unit := m["unit"]
		if unit == "" {
			unit = "piece"
		}
		tagsStr := m["tags"]
		var tags model.JSONStrings
		if tagsStr != "" {
			for _, t := range strings.Split(tagsStr, ",") {
				tags = append(tags, strings.TrimSpace(t))
			}
		}
		var existing *model.Product
		if sku != "" {
			existing, _ = productRepo.GetBySKU(sku)
		}
		if existing == nil && slug != "" {
			existing, _ = productRepo.GetBySlug(slug)
		}
		p := &model.Product{
			SKU:             sku,
			Slug:            slug,
			Title:           title,
			Description:     m["description"],
			CategoryID:      categoryID,
			Price:           price,
			DiscountPrice:   discountPrice,
			Unit:            unit,
			StockQuantity:   stockQty,
			InStock:         inStock,
			IsPublished:     isPublished,
			DeliveryTime:   m["delivery_time"],
			Tags:            tags,
			MetaTitle:       m["meta_title"],
			MetaDescription: m["meta_description"],
		}
		if existing != nil {
			p.ID = existing.ID
			p.CreatedAt = existing.CreatedAt
			if err := productRepo.Update(p); err != nil {
				res.ErrorCount++
				res.Errors = append(res.Errors, model.ImportJobError{Row: rowNum, Message: err.Error()})
				continue
			}
			res.UpdatedCount++
		} else {
			if slug == "" {
				slug = "product-" + strconv.FormatInt(int64(res.TotalRows), 10)
			}
			if sku == "" {
				sku = "SKU-" + slug
			}
			p.Slug = slug
			p.SKU = sku
			if err := productRepo.Create(p); err != nil {
				res.ErrorCount++
				res.Errors = append(res.Errors, model.ImportJobError{Row: rowNum, Message: err.Error()})
				continue
			}
			res.CreatedCount++
		}
	}
	if res.CreatedCount+res.UpdatedCount == 0 && res.ErrorCount > 0 {
		res.Status = model.ImportJobFailed
	} else {
		res.Status = model.ImportJobCompleted
	}
	return res, nil
}

func readRows(r io.Reader, format string) ([][]string, error) {
	switch strings.ToLower(format) {
	case "csv":
		reader := csv.NewReader(r)
		reader.Comma = ','
		return reader.ReadAll()
	case "xlsx":
		data, err := io.ReadAll(r)
		if err != nil {
			return nil, err
		}
		f, err := excelize.OpenReader(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		defer f.Close()
		sheets := f.GetSheetList()
		if len(sheets) == 0 {
			return nil, fmt.Errorf("no sheets")
		}
		rows, err := f.GetRows(sheets[0])
		if err != nil {
			return nil, err
		}
		return rows, nil
	default:
		return nil, fmt.Errorf("unsupported format: %s (use csv or xlsx)", format)
	}
}
