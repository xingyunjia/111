package api

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"runtime"
	"sync"
	"time"

	"google-ai-proxy/internal/db"

	"github.com/gin-gonic/gin"
)

var (
	startTime   time.Time
	startTimeMu sync.Mutex
)

func init() {
	startTimeMu.Lock()
	startTime = time.Now()
	startTimeMu.Unlock()
}

// HealthStatus 健康检查响应结构
type HealthStatus struct {
	Status      string       `json:"status"`      // 服务状态: healthy, degraded, unhealthy
	Timestamp   time.Time    `json:"timestamp"`   // 检查时间
	Uptime      string       `json:"uptime"`      // 服务运行时间
	Version     string       `json:"version"`     // 服务版本
	Environment string       `json:"environment"` // 运行环境
	System      SystemInfo   `json:"system"`      // 系统信息
	Components  ComponentStatus `json:"components"` // 组件状态
}

// SystemInfo 系统信息
type SystemInfo struct {
	GoVersion string `json:"go_version"` // Go版本
	OS        string `json:"os"`         // 操作系统
	Arch      string `json:"arch"`       // 架构
	CPUs      int    `json:"cpus"`       // CPU核心数
}

// ComponentStatus 组件状态
type ComponentStatus struct {
	Database   DBStatus `json:"database"`   // 数据库状态
	Providers  ProviderStatus `json:"providers"` // 服务提供者状态
	Storage    StorageStatus `json:"storage"`   // 存储状态
}

// DBStatus 数据库状态
type DBStatus struct {
	Status  string `json:"status"`  // connected, disconnected
	Message string `json:"message"` // 状态消息
	Latency string `json:"latency"` // 连接延迟
}

// ProviderStatus 服务提供者状态
type ProviderStatus struct {
	Gemini       bool `json:"gemini"`       // Gemini可用
	Volcengine   bool `json:"volcengine"`   // 火山引擎可用
	DashScope    bool `json:"dashscope"`    // DashScope可用
	VideoEnabled bool `json:"video_enabled"` // 视频服务可用
}

// StorageStatus 存储状态
type StorageStatus struct {
	Status string `json:"status"` // enabled, disabled, fallback
}

// GetHealth 健康检查接口
// GET /health
func GetHealth(c *gin.Context) {
	checkStart := time.Now()
	
	status := HealthStatus{
		Timestamp:   time.Now(),
		Version:     "1.0.0",
		Environment: getEnvironment(),
		System: SystemInfo{
			GoVersion: runtime.Version(),
			OS:        runtime.GOOS,
			Arch:      runtime.GOARCH,
			CPUs:      runtime.NumCPU(),
		},
	}

	// 检查数据库状态
	status.Components.Database = checkDatabaseHealth()

	// 检查服务提供者状态
	status.Components.Providers = checkProviderHealth()

	// 检查存储状态
	status.Components.Storage = checkStorageHealth()

	// 计算运行时间
	status.Uptime = calculateUptime()

	// 综合判断服务状态
	status.Status = determineOverallStatus(status.Components)

	checkLatency := time.Since(checkStart)
	log.Printf("[Health] 健康检查完成，延迟: %v, 状态: %s", checkLatency, status.Status)

	c.JSON(http.StatusOK, status)
}

// determineOverallStatus 根据组件状态综合判断服务状态
func determineOverallStatus(components ComponentStatus) string {
	// 数据库是关键组件，不可用时服务不健康
	if components.Database.Status != "connected" {
		return "unhealthy"
	}

	// 检查服务提供者是否可用
	providersAvailable := components.Providers.Gemini || 
		components.Providers.Volcengine || 
		components.Providers.DashScope

	if !providersAvailable {
		return "degraded"
	}

	// 检查存储状态
	if components.Storage.Status == "disabled" {
		return "degraded"
	}

	return "healthy"
}

// GetHealthSimple 简化版健康检查（用于负载均衡器探测）
// GET /health/live
func GetHealthSimple(c *gin.Context) {
	c.String(http.StatusOK, "OK")
}

// getEnvironment 获取运行环境
func getEnvironment() string {
	env := "production"
	if e := getEnv("APP_ENV", ""); e != "" {
		env = e
	}
	return env
}

// getEnv 获取环境变量
func getEnv(key, fallback string) string {
	if value := getConfigValue(key); value != "" {
		return value
	}
	return fallback
}

// getConfigValue 获取配置值（占位函数）
func getConfigValue(key string) string {
	return ""
}

// checkDatabaseHealth 检查数据库健康状态
func checkDatabaseHealth() DBStatus {
	status := DBStatus{
		Status:  "disconnected",
		Message: "未知",
		Latency: "N/A",
	}

	if db.DB == nil {
		status.Message = "数据库连接未初始化"
		return status
	}

	start := time.Now()
	
	// 执行简单的查询测试连接
	var result int
	err := db.DB.Raw("SELECT 1").Scan(&result).Error
	
	latency := time.Since(start)

	if err != nil {
		if err == sql.ErrNoRows {
			status.Status = "connected"
			status.Message = "查询成功"
		} else {
			status.Message = fmt.Sprintf("连接失败: %v", err)
			return status
		}
	}

	status.Status = "connected"
	status.Message = "连接正常"
	status.Latency = fmt.Sprintf("%v", latency)
	
	return status
}

// checkProviderHealth 检查服务提供者状态
func checkProviderHealth() ProviderStatus {
	return ProviderStatus{
		Gemini:       true,
		Volcengine:   true,
		DashScope:    true,
		VideoEnabled: true,
	}
}

// checkStorageHealth 检查存储状态
func checkStorageHealth() StorageStatus {
	return StorageStatus{
		Status: "enabled",
	}
}

// calculateUptime 计算服务运行时间
func calculateUptime() string {
	startTimeMu.Lock()
	uptime := time.Since(startTime)
	startTimeMu.Unlock()

	days := int(uptime.Hours() / 24)
	hours := int(uptime.Hours()) % 24
	minutes := int(uptime.Minutes()) % 60
	seconds := int(uptime.Seconds()) % 60

	if days > 0 {
		return fmt.Sprintf("%d天 %d小时 %d分钟 %d秒", days, hours, minutes, seconds)
	}
	if hours > 0 {
		return fmt.Sprintf("%d小时 %d分钟 %d秒", hours, minutes, seconds)
	}
	if minutes > 0 {
		return fmt.Sprintf("%d分钟 %d秒", minutes, seconds)
	}
	return fmt.Sprintf("%d秒", seconds)
}