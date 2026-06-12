package admin

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"google-ai-proxy/internal/auth"
	"google-ai-proxy/internal/db"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type genLicensesRequest struct {
	Prefix     string `json:"prefix"`
	Count      int    `json:"count" binding:"required,gt=0"`
	Credits    int    `json:"credits" binding:"required,gt=0"`
	ExpireDays int    `json:"expire_days"`
}

// GenerateLicenses creates a batch of license keys and stores them
func GenerateLicenses(c *gin.Context) {
	var req genLicensesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: " + err.Error()})
		return
	}

	batchNo := fmt.Sprintf("batch-%d", time.Now().Unix())
	expireAt := (*time.Time)(nil)
	if req.ExpireDays > 0 {
		t := time.Now().Add(time.Duration(req.ExpireDays) * 24 * time.Hour)
		expireAt = &t
	}

	created := make([]string, 0, req.Count)
	for i := 0; i < req.Count; i++ {
		key, err := auth.GenerateLicenseKey(req.Credits)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate license key"})
			return
		}
		id := uuid.New().String()
		lic := db.License{
			ID:          id,
			Balance:     req.Credits,
			Status:      db.LicenseStatusActive,
			ExpiresAt:   expireAt,
			UsageCount:  0,
			OriginalKey: key,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		// optional fields: prefix and batch_no stored in JSON detail; we can store prefix in OriginalKey prefix or leave as-is
		if err := db.DB.Create(&lic).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to persist license"})
			return
		}
		created = append(created, lic.ID)
	}

	c.JSON(http.StatusOK, gin.H{"created": created, "batch_no": batchNo})
}

// ListLicenses returns paginated licenses with optional status/search filter.
func ListLicenses(c *gin.Context) {
	limit, offset := parseListPagination(c)
	status := strings.TrimSpace(c.Query("status"))
	q := strings.TrimSpace(c.Query("q"))

	query := db.DB.Model(&db.License{})
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if q != "" {
		like := "%" + q + "%"
		query = query.Where("id LIKE ? OR original_key LIKE ?", like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query licenses"})
		return
	}

	var items []db.License
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query licenses"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "limit": limit, "offset": offset})
}

// DisableLicense sets a license status to disabled.
func DisableLicense(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid license id"})
		return
	}
	if err := db.DB.Model(&db.License{}).Where("id = ?", id).Update("status", db.LicenseStatusDisabled).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to disable license"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// DeleteLicense removes a license from database.
// Only unredeemed licenses can be deleted.
func DeleteLicense(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid license id"})
		return
	}

	var lic db.License
	if err := db.DB.Where("id = ?", id).First(&lic).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "license not found"})
		return
	}

	if lic.RedeemedBy != nil || lic.Status == db.LicenseStatusRedeemed {
		c.JSON(http.StatusBadRequest, gin.H{"error": "已使用的兑换码无法删除"})
		return
	}

	if err := db.DB.Delete(&lic).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete license"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}
