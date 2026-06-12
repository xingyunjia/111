package api

import (
	"net/http"
	"time"

	"google-ai-proxy/internal/provider"

	"github.com/gin-gonic/gin"
)

// GetSyncStatus 获取同步状态
// GET /api/sync/status
func GetSyncStatus(c *gin.Context) {
	status := provider.GetSyncStatus()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    status,
	})
}

// GetSyncConfig 获取同步配置
// GET /api/sync/config
func GetSyncConfig(c *gin.Context) {
	config := provider.GetSyncConfig()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    config,
	})
}

// SetSyncConfig 设置同步配置
// PUT /api/sync/config
func SetSyncConfig(c *gin.Context) {
	var config provider.SyncConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "无效的配置参数",
		})
		return
	}

	provider.SetSyncConfig(config)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "配置已更新",
	})
}

// TriggerSync 手动触发同步
// POST /api/sync/trigger
func TriggerSync(c *gin.Context) {
	provider.TriggerSync()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "同步已触发，正在后台执行",
	})
}

// SyncModels 执行同步并返回结果（阻塞方式）
// POST /api/sync/execute
func SyncModels(c *gin.Context) {
	result := provider.SyncModels()
	if result.Success {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    result,
		})
	} else {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"data":    result,
		})
	}
}

// SyncHistory 获取同步历史记录（模拟）
// GET /api/sync/history
func SyncHistory(c *gin.Context) {
	status := provider.GetSyncStatus()
	history := []gin.H{
		{
			"timestamp": status.LastSyncTime.Format(time.RFC3339),
			"status":    status.Status,
			"message":   "定时同步执行",
			"details": gin.H{
				"success_count": status.SuccessCount,
				"failed_count":  status.FailedCount,
			},
		},
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    history,
	})
}

// RegisterSyncRoutes 注册同步相关路由
func RegisterSyncRoutes(r *gin.RouterGroup) {
	syncGroup := r.Group("/sync")
	{
		syncGroup.GET("/status", GetSyncStatus)
		syncGroup.GET("/config", GetSyncConfig)
		syncGroup.PUT("/config", SetSyncConfig)
		syncGroup.POST("/trigger", TriggerSync)
		syncGroup.POST("/execute", SyncModels)
		syncGroup.GET("/history", SyncHistory)
	}
}

// StartModelSyncService 启动模型同步服务（在 main.go 中调用）
func StartModelSyncService() {
	provider.StartSyncService()
}
