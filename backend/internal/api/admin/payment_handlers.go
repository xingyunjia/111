package admin

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"google-ai-proxy/internal/db"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ListPaymentOrders returns paginated payment orders.
func ListPaymentOrders(c *gin.Context) {
	limit, offset := parseListPagination(c)
	status := strings.TrimSpace(c.Query("status"))
	userIDStr := strings.TrimSpace(c.Query("user_id"))
	provider := strings.TrimSpace(c.Query("provider"))

	query := db.DB.Model(&db.PaymentOrder{})
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if userIDStr != "" {
		if uid, err := strconv.ParseUint(userIDStr, 10, 64); err == nil {
			query = query.Where("user_id = ?", uid)
		}
	}
	if provider != "" {
		query = query.Where("provider = ?", provider)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query payment orders"})
		return
	}

	var items []db.PaymentOrder
	if err := query.Order("id DESC").Limit(limit).Offset(offset).Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query payment orders"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "limit": limit, "offset": offset})
}

// RefundPaymentOrder processes a refund for a payment order.
func RefundPaymentOrder(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payment order id"})
		return
	}

	var order db.PaymentOrder
	if err := db.DB.First(&order, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch order"})
		return
	}

	if order.Status != "paid" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "only paid orders can be refunded"})
		return
	}

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&order).Updates(map[string]interface{}{
			"status":        "refunded",
			"updated_at":    time.Now(),
		}).Error; err != nil {
			return err
		}

		var user db.User
		if err := tx.Select("id", "credits").First(&user, order.UserID).Error; err != nil {
			return err
		}

		if err := tx.Model(&db.User{}).Where("id = ?", order.UserID).
			UpdateColumn("credits", gorm.Expr("credits + ?", order.Diamonds)).Error; err != nil {
			return err
		}

		record := db.CreditTransaction{
			UserID:       order.UserID,
			Delta:        order.Diamonds,
			BalanceAfter: user.Credits + order.Diamonds,
			Type:         "refund",
			Source:       "payment_refund",
			SourceID:     strconv.FormatUint(order.ID, 10),
			Note:         "payment refund for order " + order.OrderNo,
			CreatedAt:    time.Now(),
		}
		return tx.Create(&record).Error
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to refund order"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
