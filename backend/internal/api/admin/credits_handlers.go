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

type grantCreditsRequest struct {
	UserIDs []uint64 `json:"user_ids" binding:"required"`
	Delta   int      `json:"delta" binding:"required,ne=0"`
	Note    string   `json:"note"`
}

// GrantCredits grants or deducts credits for multiple users via transaction and writes credit_transactions.
func GrantCredits(c *gin.Context) {
	var req grantCreditsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: " + err.Error()})
		return
	}

	operatorID := c.GetString("adminOperatorID")
	if operatorID == "" {
		operatorID = "admin_console"
	}

	err := db.DB.Transaction(func(tx *gorm.DB) error {
		for _, uid := range req.UserIDs {
			if err := tx.Model(&db.User{}).Where("id = ?", uid).
				UpdateColumn("credits", gorm.Expr("credits + ?", req.Delta)).Error; err != nil {
				return err
			}
			var user db.User
			if err := tx.Select("id", "credits").First(&user, uid).Error; err != nil {
				return err
			}

			txRecord := db.CreditTransaction{
				UserID:       uid,
				Delta:        req.Delta,
				BalanceAfter: user.Credits,
				Type:         "admin_adjust",
				Source:       "admin_console",
				SourceID:     operatorID,
				Note:         req.Note,
				CreatedAt:    time.Now(),
			}
			if err := tx.Create(&txRecord).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to grant credits"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ListCreditTransactions returns paginated credit transactions with filters.
func ListCreditTransactions(c *gin.Context) {
	limit, offset := parseListPagination(c)
	userIDStr := strings.TrimSpace(c.Query("user_id"))
	txType := strings.TrimSpace(c.Query("type"))
	source := strings.TrimSpace(c.Query("source"))

	query := db.DB.Model(&db.CreditTransaction{})
	if userIDStr != "" {
		if uid, err := strconv.ParseUint(userIDStr, 10, 64); err == nil {
			query = query.Where("user_id = ?", uid)
		}
	}
	if txType != "" {
		query = query.Where("type = ?", txType)
	}
	if source != "" {
		query = query.Where("source = ?", source)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query transactions"})
		return
	}

	var items []db.CreditTransaction
	if err := query.Order("id DESC").Limit(limit).Offset(offset).Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query transactions"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "limit": limit, "offset": offset})
}
