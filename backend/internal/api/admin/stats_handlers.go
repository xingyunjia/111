package admin

import (
	"net/http"

	"google-ai-proxy/internal/db"

	"github.com/gin-gonic/gin"
)

// DashboardStats returns overview statistics for the admin dashboard.
func DashboardStats(c *gin.Context) {
	var totalUsers int64
	db.DB.Model(&db.User{}).Count(&totalUsers)

	var totalGenerations int64
	db.DB.Model(&db.Generation{}).Count(&totalGenerations)

	var totalInspirations int64
	db.DB.Model(&db.InspirationPost{}).Count(&totalInspirations)

	var pendingReviews int64
	db.DB.Model(&db.InspirationPost{}).Where("review_status = ?", "pending").Count(&pendingReviews)

	var totalCredits int64
	db.DB.Model(&db.User{}).Select("COALESCE(SUM(credits), 0)").Scan(&totalCredits)

	var totalOrders int64
	db.DB.Model(&db.PaymentOrder{}).Count(&totalOrders)

	c.JSON(http.StatusOK, gin.H{
		"total_users":         totalUsers,
		"total_generations":   totalGenerations,
		"total_inspirations":  totalInspirations,
		"pending_reviews":     pendingReviews,
		"total_credits":       totalCredits,
		"total_orders":        totalOrders,
	})
}
