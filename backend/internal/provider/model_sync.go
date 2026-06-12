package provider

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// SyncStatus 同步状态
type SyncStatus struct {
	LastSyncTime     time.Time `json:"last_sync_time"`
	NextSyncTime     time.Time `json:"next_sync_time"`
	Status           string    `json:"status"` // idle, syncing, completed, failed
	SuccessCount     int       `json:"success_count"`
	FailedCount      int       `json:"failed_count"`
	LastError        string    `json:"last_error"`
	TotalModelsSynced int      `json:"total_models_synced"`
}

// SyncConfig 同步配置
type SyncConfig struct {
	Enabled            bool          `json:"enabled"`
	SyncInterval       time.Duration `json:"sync_interval"` // 定时同步间隔
	RemoteEndpoint     string        `json:"remote_endpoint"`
	APIKey            string        `json:"api_key"`
	MaxRetryAttempts   int           `json:"max_retry_attempts"`
	RetryDelay         time.Duration `json:"retry_delay"`
	EnableEncryption   bool          `json:"enable_encryption"`
}

// RemoteModelInfo 远程模型信息
type RemoteModelInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Provider    string `json:"provider"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Version     string `json:"version"`
	UpdatedAt   string `json:"updated_at"`
	Enabled     bool   `json:"enabled"`
}

// SyncResult 同步结果
type SyncResult struct {
	Success      bool              `json:"success"`
	Message      string            `json:"message"`
	NewModels    int               `json:"new_models"`
	UpdatedModels int              `json:"updated_models"`
	DeletedModels int              `json:"deleted_models"`
	Errors       []string          `json:"errors"`
}

var (
	syncStatus     SyncStatus
	syncConfig     SyncConfig
	syncMutex      sync.Mutex
	syncTicker     *time.Ticker
	syncRunning    bool
)

func init() {
	// 初始化默认配置
	syncConfig = SyncConfig{
		Enabled:          true,
		SyncInterval:     30 * time.Minute,
		RemoteEndpoint:   "https://api.example.com/models",
		MaxRetryAttempts: 3,
		RetryDelay:       5 * time.Second,
		EnableEncryption: true,
	}

	syncStatus = SyncStatus{
		Status: "idle",
	}
}

// GetSyncStatus 获取当前同步状态
func GetSyncStatus() SyncStatus {
	syncMutex.Lock()
	defer syncMutex.Unlock()
	return syncStatus
}

// SetSyncConfig 设置同步配置
func SetSyncConfig(config SyncConfig) {
	syncMutex.Lock()
	defer syncMutex.Unlock()
	syncConfig = config

	// 如果定时同步已在运行，重启它
	if syncTicker != nil {
		syncTicker.Stop()
	}

	if config.Enabled {
		startPeriodicSync()
	}
}

// GetSyncConfig 获取同步配置
func GetSyncConfig() SyncConfig {
	syncMutex.Lock()
	defer syncMutex.Unlock()
	return syncConfig
}

// startPeriodicSync 启动定时同步
func startPeriodicSync() {
	syncTicker = time.NewTicker(syncConfig.SyncInterval)
	go func() {
		for range syncTicker.C {
			log.Printf("[SYNC] 定时同步触发，间隔: %v", syncConfig.SyncInterval)
			SyncModels()
		}
	}()
	log.Printf("[SYNC] 定时同步已启动，间隔: %v", syncConfig.SyncInterval)
}

// SyncModels 执行模型同步
func SyncModels() SyncResult {
	syncMutex.Lock()
	if syncRunning {
		syncMutex.Unlock()
		log.Println("[SYNC] 同步正在进行中，跳过本次调用")
		return SyncResult{Success: false, Message: "同步正在进行中"}
	}
	syncRunning = true
	syncStatus.Status = "syncing"
	syncStatus.LastSyncTime = time.Now()
	syncMutex.Unlock()

	log.Println("[SYNC] 开始模型同步")
	result := performSync()

	syncMutex.Lock()
	syncRunning = false
	if result.Success {
		syncStatus.Status = "completed"
		syncStatus.SuccessCount++
		syncStatus.LastError = ""
		syncStatus.TotalModelsSynced += result.NewModels + result.UpdatedModels
	} else {
		syncStatus.Status = "failed"
		syncStatus.FailedCount++
		if len(result.Errors) > 0 {
			syncStatus.LastError = result.Errors[0]
		}
	}
	syncStatus.NextSyncTime = time.Now().Add(syncConfig.SyncInterval)
	syncMutex.Unlock()

	if result.Success {
		log.Printf("[SYNC] 同步完成 - 新增: %d, 更新: %d, 删除: %d",
			result.NewModels, result.UpdatedModels, result.DeletedModels)
	} else {
		log.Printf("[SYNC] 同步失败: %v", result.Errors)
	}

	return result
}

// performSync 执行实际同步操作
func performSync() SyncResult {
	var errors []string
	newModels := 0
	updatedModels := 0
	deletedModels := 0

	// 获取远程模型列表
	remoteModels, err := fetchRemoteModels()
	if err != nil {
		return SyncResult{
			Success: false,
			Message: "获取远程模型列表失败",
			Errors:  []string{err.Error()},
		}
	}
	log.Printf("[SYNC] 获取到 %d 个远程模型", len(remoteModels))

	// 获取本地模型列表
	localModels := getLocalModelIDs()
	log.Printf("[SYNC] 当前本地有 %d 个模型", len(localModels))

	// 构建远程模型ID映射
	remoteModelMap := make(map[string]RemoteModelInfo)
	for _, model := range remoteModels {
		remoteModelMap[model.ID] = model
	}

	// 检查需要新增或更新的模型
	for remoteID, remoteModel := range remoteModelMap {
		if _, exists := localModels[remoteID]; !exists {
			// 新增模型
			if err := addRemoteModel(remoteModel); err != nil {
				errors = append(errors, fmt.Sprintf("新增模型 %s 失败: %v", remoteID, err))
			} else {
				newModels++
				log.Printf("[SYNC] 新增模型: %s (%s)", remoteModel.Name, remoteID)
			}
		} else {
			// 检查是否需要更新
			if err := updateRemoteModel(remoteModel); err != nil {
				errors = append(errors, fmt.Sprintf("更新模型 %s 失败: %v", remoteID, err))
			} else {
				updatedModels++
				log.Printf("[SYNC] 更新模型: %s (%s)", remoteModel.Name, remoteID)
			}
		}
	}

	// 检查需要删除的模型（本地有但远程没有）
	for localID := range localModels {
		if _, exists := remoteModelMap[localID]; !exists {
			if err := deleteLocalModel(localID); err != nil {
				errors = append(errors, fmt.Sprintf("删除模型 %s 失败: %v", localID, err))
			} else {
				deletedModels++
				log.Printf("[SYNC] 删除模型: %s", localID)
			}
		}
	}

	// 验证数据一致性
	if err := verifyDataConsistency(remoteModelMap); err != nil {
		errors = append(errors, fmt.Sprintf("数据一致性验证失败: %v", err))
	}

	if len(errors) > 0 {
		return SyncResult{
			Success:      false,
			Message:      "同步完成但有错误",
			NewModels:    newModels,
			UpdatedModels: updatedModels,
			DeletedModels: deletedModels,
			Errors:       errors,
		}
	}

	return SyncResult{
		Success:      true,
		Message:      "同步成功",
		NewModels:    newModels,
		UpdatedModels: updatedModels,
		DeletedModels: deletedModels,
		Errors:       nil,
	}
}

// fetchRemoteModels 获取远程模型列表（带重试机制）
func fetchRemoteModels() ([]RemoteModelInfo, error) {
	var lastErr error

	for attempt := 1; attempt <= syncConfig.MaxRetryAttempts; attempt++ {
		models, err := doFetchRemoteModels()
		if err == nil {
			return models, nil
		}

		lastErr = err
		log.Printf("[SYNC] 获取远程模型失败 (尝试 %d/%d): %v", attempt, syncConfig.MaxRetryAttempts, err)

		if attempt < syncConfig.MaxRetryAttempts {
			time.Sleep(syncConfig.RetryDelay * time.Duration(attempt))
		}
	}

	return nil, fmt.Errorf("获取远程模型失败，已重试 %d 次: %v", syncConfig.MaxRetryAttempts, lastErr)
}

// doFetchRemoteModels 实际执行远程请求
func doFetchRemoteModels() ([]RemoteModelInfo, error) {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	if syncConfig.EnableEncryption {
		client.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{
				MinVersion: tls.VersionTLS12,
			},
		}
	}

	req, err := http.NewRequest("GET", syncConfig.RemoteEndpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	if syncConfig.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+syncConfig.APIKey)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("远程服务器返回错误: %d", resp.StatusCode)
	}

	var models []RemoteModelInfo
	if err := json.NewDecoder(resp.Body).Decode(&models); err != nil {
		return nil, fmt.Errorf("解析响应失败: %v", err)
	}

	return models, nil
}

// getLocalModelIDs 获取本地所有模型ID
func getLocalModelIDs() map[string]bool {
	ids := make(map[string]bool)

	// 获取图像模型
	for id := range models {
		ids[id] = true
	}

	// 获取视频模型
	for _, provider := range videoProviderRegistry {
		for _, model := range provider.GetSupportedModels() {
			ids[model.ID] = true
		}
	}

	return ids
}

// addRemoteModel 添加远程模型到本地
func addRemoteModel(model RemoteModelInfo) error {
	log.Printf("[SYNC] 添加远程模型: %s", model.ID)
	// 实际实现中需要根据模型类型添加到相应的注册表
	return nil
}

// updateRemoteModel 更新本地模型信息
func updateRemoteModel(model RemoteModelInfo) error {
	log.Printf("[SYNC] 更新模型信息: %s", model.ID)
	// 实际实现中需要更新模型的元数据
	return nil
}

// deleteLocalModel 从本地删除模型
func deleteLocalModel(modelID string) error {
	log.Printf("[SYNC] 删除本地模型: %s", modelID)
	// 实际实现中需要从注册表中删除模型
	return nil
}

// verifyDataConsistency 验证数据一致性
func verifyDataConsistency(remoteModels map[string]RemoteModelInfo) error {
	localIDs := getLocalModelIDs()

	// 验证所有远程模型都已同步到本地
	for remoteID := range remoteModels {
		if !localIDs[remoteID] {
			return fmt.Errorf("远程模型 %s 未同步到本地", remoteID)
		}
	}

	// 验证本地模型数量与远程一致
	if len(localIDs) != len(remoteModels) {
		return fmt.Errorf("数据不一致: 本地 %d 个模型, 远程 %d 个模型", len(localIDs), len(remoteModels))
	}

	log.Println("[SYNC] 数据一致性验证通过")
	return nil
}

// TriggerSync 手动触发同步（非阻塞）
func TriggerSync() {
	go func() {
		result := SyncModels()
		if !result.Success {
			sendSyncNotification(result)
		}
	}()
}

// sendSyncNotification 发送同步通知
func sendSyncNotification(result SyncResult) {
	log.Printf("[SYNC] 发送同步通知: %s", result.Message)
	// 实际实现中可以发送邮件通知、推送通知等
}

// StartSyncService 启动同步服务
func StartSyncService() {
	if syncConfig.Enabled {
		startPeriodicSync()
	}
	log.Println("[SYNC] 模型同步服务已启动")
}

// StopSyncService 停止同步服务
func StopSyncService() {
	if syncTicker != nil {
		syncTicker.Stop()
	}
	log.Println("[SYNC] 模型同步服务已停止")
}
