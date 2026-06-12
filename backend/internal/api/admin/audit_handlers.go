package admin

import (
	"net/http"
	"strconv"
	"strings"

	"google-ai-proxy/internal/db"

	"github.com/gin-gonic/gin"
)

// ListAuditLogs returns paginated admin audit logs.
func ListAuditLogs(c *gin.Context) {
	limit, offset := parseListPagination(c)
	action := strings.TrimSpace(c.Query("action"))
	adminID := strings.TrimSpace(c.Query("admin_id"))
	targetStr := strings.TrimSpace(c.Query("target_user_id"))

	query := db.DB.Model(&db.AdminAuditLog{})
	if action != "" {
		query = query.Where("action = ?", action)
	}
	if adminID != "" {
		query = query.Where("admin_id = ?", adminID)
	}
	if targetStr != "" {
		if tid, err := strconv.ParseUint(targetStr, 10, 64); err == nil {
			query = query.Where("target_user_id = ?", tid)
		}
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query audit logs"})
		return
	}

	var items []db.AdminAuditLog
	if err := query.Order("id DESC").Limit(limit).Offset(offset).Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query audit logs"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "limit": limit, "offset": offset})
}
