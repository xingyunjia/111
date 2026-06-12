package api

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"google-ai-proxy/internal/db"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// LinuxDoCreditNotify 处理 LinuxDo 积分通知
func LinuxDoCreditNotify(c *gin.Context) {
	// 简单的实现，实际可以根据需求处理
	log.Println("Received LinuxDo credit notify")
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// CreatePaymentOrder 创建支付订单
func CreatePaymentOrder(c *gin.Context) {
	userID := c.GetUint64("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "please login first"})
		return
	}

	type CreateOrderRequest struct {
		PackageID string `json:"package_id" binding:"required"`
	}
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	// TODO: 根据 package_id 获取套餐信息
	packageID := strings.TrimSpace(req.PackageID)
	// 这里我们简单处理，实际应该从配置或数据库中获取套餐
	// 钻石比例: 1 CNY = 100 diamonds
	diamonds := 1000 // 10元 * 100
	if packageID == "pro" {
		diamonds = 5000 // 50元 * 100
	} else if packageID == "premium" {
		diamonds = 10000 // 100元 * 100
	}

	orderNo := fmt.Sprintf("%d%s", time.Now().UnixNano(), uuid.New().String()[:8])
	now := time.Now()

	order := db.PaymentOrder{
		OrderNo:    orderNo,
		UserID:     userID,
		Provider:   "linuxdo",
		PlanName:   packageID,
		Diamonds:   diamonds,
		Status:     "pending",
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := db.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create order"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order_no": orderNo,
		"package_id": packageID,
		"diamonds": diamonds,
		"status": "pending",
		"created_at": now.UnixMilli(),
	})
}

// GetPaymentStatus 获取支付状态
func GetPaymentStatus(c *gin.Context) {
	userID := c.GetUint64("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "please login first"})
		return
	}

	orderNo := strings.TrimSpace(c.Param("orderNo"))
	if orderNo == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order no"})
		return
	}

	var order db.PaymentOrder
	if err := db.DB.Where("order_no = ? AND user_id = ?", orderNo, userID).First(&order).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query order"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order_no": order.OrderNo,
		"package_id": order.PlanName,
		"diamonds": order.Diamonds,
		"status": order.Status,
		"created_at": order.CreatedAt.UnixMilli(),
		"updated_at": order.UpdatedAt.UnixMilli(),
	})
}

// GetPaymentOrders 获取我的支付订单列表
func GetPaymentOrders(c *gin.Context) {
	userID := c.GetUint64("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "please login first"})
		return
	}

	limit, offset := parseListPagination(c)
	status := strings.TrimSpace(c.Query("status"))

	query := db.DB.Model(&db.PaymentOrder{}).Where("user_id = ?", userID)
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query orders"})
		return
	}

	var orders []db.PaymentOrder
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query orders"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"items": orders,
		"total": total,
		"limit": limit,
		"offset": offset,
	})
}
