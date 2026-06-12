package provider

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"google-ai-proxy/internal/config"
)

// VolcengineVideoProvider 火山引擎视频生成
type VolcengineVideoProvider struct{}

// 火山引擎支持的模型 (仅保留以下两个模型)
// Enabled models: doubao-seedance-2-0-260128, doubao-seedance-2-0-fast-260128
var volcengineVideoModels = []VideoModel{
	// Seedance-2.0 - 升级版文生视频
	{
		ID:          "doubao-seedance-2-0-260128",
		Name:        "Seedance-2.0",
		Provider:    "volcengine",
		Description: "升级版，更强的文本理解",
		Category:    "text-to-video",
	},
	// Seedance-2.0 Fast - 快速生成版本
	{
		ID:          "doubao-seedance-2-0-fast-260128",
		Name:        "Seedance-2.0 Fast",
		Provider:    "volcengine",
		Description: "快速版本，生成速度优先",
		Category:    "text-to-video",
	},
	/* 以下模型已暂时禁用 (Temporarily disabled)
	 * Reason: Only specific models are enabled per system configuration
	 * To re-enable, uncomment the desired model(s) below.
	 */

	// ========== Seedance 系列 (已禁用) ==========
	/*
		{
			ID:          "doubao-seedance-1-5-pro-251215",
			Name:        "Seedance-1.5",
			Provider:    "volcengine",
			Description: "基础文生视频模型",
			Category:    "text-to-video",
		},
		{
			ID:          "doubao-seedance-2-0-pro-251215",
			Name:        "Seedance-2.0 Pro",
			Provider:    "volcengine",
			Description: "专业升级版，更强的文本理解",
			Category:    "text-to-video",
		},
	*/

	// ========== Seedream 系列 (已禁用) ==========
	/*
		{
			ID:          "doubao-seedream-5-0-260128",
			Name:        "Seedream-5.0",
			Provider:    "volcengine",
			Description: "高质量文生图模型",
			Category:    "text-to-image",
		},
		{
			ID:          "doubao-seedream-5-0-lite",
			Name:        "Seedream-5.0 Lite",
			Provider:    "volcengine",
			Description: "轻量版文生图模型",
			Category:    "text-to-image",
		},
		{
			ID:          "doubao-seedream-4-5",
			Name:        "Seedream-4.5",
			Provider:    "volcengine",
			Description: "高质量文生图模型",
			Category:    "text-to-image",
		},
		{
			ID:          "doubao-seedream-4-5-lite",
			Name:        "Seedream-4.5 Lite",
			Provider:    "volcengine",
			Description: "轻量版文生图模型",
			Category:    "text-to-image",
		},
	*/

	// ========== HappyHorse 其他模型 (已禁用) ==========
	/*
		{
			ID:          "happyhorse-1.0-i2v",
			Name:        "HappyHorse-1.0-I2V",
			Provider:    "volcengine",
			Description: "图片转视频，动作流畅",
			Category:    "image-to-video",
		},
		{
			ID:          "happyhorse-1.0-r2v",
			Name:        "HappyHorse-1.0-R2V",
			Provider:    "volcengine",
			Description: "参考生视频，支持9张参考图",
			Category:    "reference-to-video",
		},
		{
			ID:          "happyhorse-1.0-video-edit",
			Name:        "HappyHorse-1.0-Video-Edit",
			Provider:    "volcengine",
			Description: "文本指令编辑视频",
			Category:    "video-editing",
		},
	*/

	// ========== 万相 2.7 其他模型 (已禁用) ==========
	/*
		{
			ID:          "wan2.7-i2v",
			Name:        "万相2.7-I2V",
			Provider:    "volcengine",
			Description: "高质量图生视频，运动流畅",
			Category:    "image-to-video",
		},
		{
			ID:          "wan2.7-r2v",
			Name:        "万相2.7-R2V",
			Provider:    "volcengine",
			Description: "参考生视频，支持混合参考",
			Category:    "reference-to-video",
		},
		{
			ID:          "wan2.7-videoedit",
			Name:        "万相2.7-VideoEdit",
			Provider:    "volcengine",
			Description: "高级视频编辑，自然语言控制",
			Category:    "video-editing",
		},
	*/

	// ========== 万相 2.6 系列 (已禁用) ==========
	/*
		{
			ID:          "wan2.6-t2i",
			Name:        "万相2.6-T2I",
			Provider:    "volcengine",
			Description: "电影级文生图，美学表现完美",
			Category:    "text-to-image",
		},
	*/
}

const (
	volcengineVideoAPIEndpoint = "https://ark.cn-beijing.volces.com/api/v3/contents/generations/tasks"
)

// volcengineVideoRequest 火山引擎视频生成API请求体
type volcengineVideoRequest struct {
	Model         string                   `json:"model"`
	Content       []volcengineVideoContent `json:"content"`
	Resolution    string                   `json:"resolution,omitempty"`
	Ratio         string                   `json:"ratio,omitempty"`
	Duration      int                      `json:"duration,omitempty"`
	GenerateAudio bool                     `json:"generate_audio"`
	Watermark     bool                     `json:"watermark"`
}

type volcengineVideoContent struct {
	Type     string                   `json:"type"`                // text, image_url
	Text     string                   `json:"text,omitempty"`      // 文本内容
	ImageURL *volcengineVideoImageURL `json:"image_url,omitempty"` // 图片内容
	Role     string                   `json:"role,omitempty"`      // first_frame, last_frame
}

type volcengineVideoImageURL struct {
	URL string `json:"url"` // 图片URL或Base64
}

// volcengineVideoResponse 创建任务响应
type volcengineVideoResponse struct {
	ID    string `json:"id"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// volcengineVideoTaskResponse 查询任务响应
type volcengineVideoTaskResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Status  string `json:"status"` // queued, running, succeeded, failed, expired
	Content *struct {
		VideoURL     string `json:"video_url"`
		LastFrameURL string `json:"last_frame_url,omitempty"`
	} `json:"content,omitempty"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
	Usage *struct {
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage,omitempty"`
	CreatedAt             int64  `json:"created_at"`
	UpdatedAt             int64  `json:"updated_at"`
	Seed                  int64  `json:"seed"`
	Resolution            string `json:"resolution"`
	Ratio                 string `json:"ratio"`
	Duration              int    `json:"duration"`
	FramesPerSecond       int    `json:"framespersecond"`
	GenerateAudio         bool   `json:"generate_audio"`
	Draft                 bool   `json:"draft"`
	ServiceTier           string `json:"service_tier"`
	ExecutionExpiresAfter int    `json:"execution_expires_after"`
}

// NewVolcengineVideoProvider 创建火山引擎视频Provider
func NewVolcengineVideoProvider() *VolcengineVideoProvider {
	return &VolcengineVideoProvider{}
}

// GetProviderName 返回服务商名称
func (v *VolcengineVideoProvider) GetProviderName() string {
	return "volcengine"
}

// IsAvailable 检查服务是否可用
func (v *VolcengineVideoProvider) IsAvailable() bool {
	if config.GetAppEnv() == "dev" {
		return true
	}
	return config.GetVolcengineAPIKey() != ""
}

// GetSupportedModels 返回支持的模型列表
func (v *VolcengineVideoProvider) GetSupportedModels() []VideoModel {
	return volcengineVideoModels
}

// CalculateCredits 计算视频生成所需钻石
func (v *VolcengineVideoProvider) CalculateCredits(resolution string, duration int, generateAudio bool) int {
	// 每秒基础价格
	basePerSecond := map[string]float64{
		"480p":  6.0,
		"720p":  10.0,
		"1080p": 16.0,
	}

	base, ok := basePerSecond[resolution]
	if !ok {
		base = 10.0
	}

	credits := base * float64(duration)
	if generateAudio {
		credits *= 1.2
	}
	return int(credits)
}

// CreateVideoTask 创建视频生成任务
func (v *VolcengineVideoProvider) CreateVideoTask(req VideoGenerateRequest) (*VideoTaskResult, error) {
	apiKey := config.GetVolcengineAPIKey()
	if apiKey == "" {
		return nil, fmt.Errorf("服务未配置，请联系管理员")
	}

	// 构建请求内容
	content := make([]volcengineVideoContent, 0)

	// 添加文本内容
	if req.Prompt != "" {
		content = append(content, volcengineVideoContent{
			Type: "text",
			Text: req.Prompt,
		})
	}

	// 根据模式添加图片
	switch req.Mode {
	case "first-frame":
		if req.FirstFrame != "" {
			content = append(content, volcengineVideoContent{
				Type: "image_url",
				ImageURL: &volcengineVideoImageURL{
					URL: "data:image/png;base64," + req.FirstFrame,
				},
				Role: "first_frame",
			})
		}
	case "first-last-frame":
		if req.FirstFrame != "" {
			content = append(content, volcengineVideoContent{
				Type: "image_url",
				ImageURL: &volcengineVideoImageURL{
					URL: "data:image/png;base64," + req.FirstFrame,
				},
				Role: "first_frame",
			})
		}
		if req.LastFrame != "" {
			content = append(content, volcengineVideoContent{
				Type: "image_url",
				ImageURL: &volcengineVideoImageURL{
					URL: "data:image/png;base64," + req.LastFrame,
				},
				Role: "last_frame",
			})
		}
	}

	// 确定使用的模型
	modelID := req.Model
	if modelID == "" {
		modelID = volcengineVideoModels[0].ID
	}

	// 构建请求体
	reqBody := volcengineVideoRequest{
		Model:         modelID,
		Content:       content,
		Resolution:    req.Resolution,
		Ratio:         req.Ratio,
		Duration:      req.Duration,
		GenerateAudio: req.GenerateAudio,
		Watermark:     false,
	}

	// 设置默认值
	if reqBody.Resolution == "" {
		reqBody.Resolution = "720p"
	}
	if reqBody.Ratio == "" {
		reqBody.Ratio = "16:9"
	}
	if reqBody.Duration == 0 || reqBody.Duration < 4 {
		reqBody.Duration = 5
	}
	if reqBody.Duration > 12 {
		reqBody.Duration = 12
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		log.Printf("[VolcengineVideo] 错误: 请求体序列化失败 - %v", err)
		return nil, err
	}

	log.Printf("[VolcengineVideo] 创建视频任务: mode=%s, resolution=%s, ratio=%s, duration=%d, audio=%v",
		req.Mode, reqBody.Resolution, reqBody.Ratio, reqBody.Duration, reqBody.GenerateAudio)

	// 发送请求
	client := &http.Client{Timeout: 60 * time.Second}
	httpReq, err := http.NewRequest("POST", volcengineVideoAPIEndpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := client.Do(httpReq)
	if err != nil {
		log.Printf("[VolcengineVideo] 请求失败: %v", err)
		return nil, fmt.Errorf("生成失败: %s", sanitizeHTTPError(err))
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		log.Printf("[VolcengineVideo] API返回错误: status=%d, body=%s", resp.StatusCode, string(body))
		return nil, fmt.Errorf("生成失败 (状态码 %d)", resp.StatusCode)
	}

	var result volcengineVideoResponse
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("[VolcengineVideo] 解析响应失败: %v, body=%s", err, string(body))
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.Error != nil {
		log.Printf("[VolcengineVideo] 任务创建失败: code=%s, message=%s", result.Error.Code, result.Error.Message)
		return nil, fmt.Errorf("创建任务失败: %s", result.Error.Message)
	}

	log.Printf("[VolcengineVideo] 任务创建成功: task_id=%s", result.ID)

	return &VideoTaskResult{
		TaskID: result.ID,
		Status: "queued",
	}, nil
}

// GetVideoTaskStatus 查询视频任务状态
func (v *VolcengineVideoProvider) GetVideoTaskStatus(taskID string) (*VideoTaskStatusResponse, error) {
	apiKey := config.GetVolcengineAPIKey()
	if apiKey == "" {
		return nil, fmt.Errorf("服务未配置，请联系管理员")
	}

	url := volcengineVideoAPIEndpoint + "/" + taskID

	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[VolcengineVideo] 查询任务失败: %v", err)
		return nil, fmt.Errorf("生成失败: %s", sanitizeHTTPError(err))
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		log.Printf("[VolcengineVideo] 查询任务返回错误: status=%d, body=%s", resp.StatusCode, string(body))
		return nil, fmt.Errorf("查询任务返回错误: %s", string(body))
	}

	var result volcengineVideoTaskResponse
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("[VolcengineVideo] 解析任务状态失败: %v", err)
		return nil, fmt.Errorf("解析任务状态失败: %w", err)
	}

	log.Printf("[VolcengineVideo] 任务状态: task_id=%s, status=%s", taskID, result.Status)

	// 转换为通用响应格式
	response := &VideoTaskStatusResponse{
		TaskID: result.ID,
		Status: result.Status,
	}

	if result.Content != nil {
		response.VideoURL = result.Content.VideoURL
	}

	if result.Error != nil {
		response.ErrorCode = result.Error.Code
		response.ErrorMessage = result.Error.Message
	}

	// 保存原始响应
	rawResp := make(map[string]interface{})
	json.Unmarshal(body, &rawResp)
	response.RawResponse = rawResp

	return response, nil
}

// init 注册火山引擎视频Provider
func init() {
	RegisterVideoProvider("volcengine", NewVolcengineVideoProvider())
}
