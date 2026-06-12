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

// DashScopeVideoProvider 阿里云DashScope视频生成
type DashScopeVideoProvider struct{}

// 阿里云DashScope独有视频模型 (与火山引擎重叠的模型沿用火山引擎版本)
// 仅保留海报生成模型，视频模型已禁用
var dashScopeVideoModels = []VideoModel{
	{
		ID:          "wanx-poster-generation-v1",
		Name:        "阿里云 WanX 海报",
		Provider:    "dashscope",
		Description: "阿里云海报生成",
		Category:    "text-to-image",
	},
	/* 以下视频模型已暂时禁用 (Temporarily disabled)
	 * Reason: Only Seedance-2.0 and Seedance-2.0 Fast are enabled per system configuration
	 * To re-enable, uncomment the desired model(s) below.
	{
		ID:          "wan2.6-i2v-flash",
		Name:        "阿里云 Wan 2.6 Flash",
		Provider:    "dashscope",
		Description: "阿里云Wan 2.6快速版",
		Category:    "image-to-video",
	},
	{
		ID:          "wan2.5-t2v-preview",
		Name:        "阿里云 Wan 2.5 T2V",
		Provider:    "dashscope",
		Description: "阿里云Wan 2.5文生视频",
		Category:    "text-to-video",
	},
	{
		ID:          "wan2.2-i2v-plus",
		Name:        "阿里云 Wan 2.2 I2V Plus",
		Provider:    "dashscope",
		Description: "阿里云Wan 2.2图生视频增强版",
		Category:    "image-to-video",
	},
	{
		ID:          "wan2.5-i2v-preview",
		Name:        "阿里云 Wan 2.5 I2V Preview",
		Provider:    "dashscope",
		Description: "阿里云Wan 2.5图生视频预览版",
		Category:    "image-to-video",
	},
	*/
}

const (
	dashScopeAPIEndpoint = "https://dashscope.aliyuncs.com/api/v1/services/aigc/video/generation"
)

// dashScopeVideoRequest 阿里云DashScope视频生成API请求体
type dashScopeVideoRequest struct {
	Model      string               `json:"model"`
	Input      dashScopeVideoInput  `json:"input"`
	Parameters dashScopeVideoParams `json:"parameters"`
}

type dashScopeVideoInput struct {
	Prompt          string   `json:"prompt"`                     // 提示词
	ImageURL        string   `json:"image_url,omitempty"`        // 首帧图片URL或base64
	ReferenceImages []string `json:"reference_images,omitempty"` // 参考图列表
	VideoURL        string   `json:"video_url,omitempty"`        // 视频编辑时的源视频
}

type dashScopeVideoParams struct {
	Ratio         string `json:"ratio,omitempty"`          // 宽高比
	Resolution    string `json:"resolution,omitempty"`     // 分辨率
	Duration      int    `json:"duration,omitempty"`       // 时长(秒)
	GenerateAudio bool   `json:"generate_audio,omitempty"` // 是否生成音频
	Watermark     bool   `json:"watermark,omitempty"`      // 是否添加水印
	OutputFormat  string `json:"output_format,omitempty"`  // 输出格式
}

// dashScopeVideoResponse 创建任务响应
type dashScopeVideoResponse struct {
	Output    *dashScopeVideoOutput `json:"output"`
	RequestID string                `json:"request_id"`
	Error     *dashScopeError       `json:"error"`
}

type dashScopeVideoOutput struct {
	TaskID   string `json:"task_id"`
	Status   string `json:"status"` // PENDING, RUNNING, SUCCEEDED, FAILED
	VideoURL string `json:"video_url"`
}

// dashScopeTaskResponse 查询任务响应
type dashScopeTaskResponse struct {
	Output    *dashScopeVideoOutput `json:"output"`
	RequestID string                `json:"request_id"`
	Error     *dashScopeError       `json:"error"`
}

type dashScopeError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// NewDashScopeVideoProvider 创建阿里云DashScope视频Provider
func NewDashScopeVideoProvider() *DashScopeVideoProvider {
	return &DashScopeVideoProvider{}
}

// GetProviderName 返回服务商名称
func (d *DashScopeVideoProvider) GetProviderName() string {
	return "dashscope"
}

// IsAvailable 检查服务是否可用
func (d *DashScopeVideoProvider) IsAvailable() bool {
	if config.GetAppEnv() == "dev" {
		return true
	}
	return config.GetDashScopeAPIKey() != ""
}

// GetSupportedModels 返回支持的模型列表
func (d *DashScopeVideoProvider) GetSupportedModels() []VideoModel {
	return dashScopeVideoModels
}

// CalculateCredits 计算视频生成所需钻石
func (d *DashScopeVideoProvider) CalculateCredits(resolution string, duration int, generateAudio bool) int {
	basePerSecond := map[string]float64{
		"480p":  5.0,
		"720p":  8.0,
		"1080p": 14.0,
	}

	base, ok := basePerSecond[resolution]
	if !ok {
		base = 8.0
	}

	credits := base * float64(duration)
	if generateAudio {
		credits *= 1.15
	}
	return int(credits)
}

// CreateVideoTask 创建视频生成任务
func (d *DashScopeVideoProvider) CreateVideoTask(req VideoGenerateRequest) (*VideoTaskResult, error) {
	apiKey := config.GetDashScopeAPIKey()
	if apiKey == "" {
		return nil, fmt.Errorf("服务未配置，请联系管理员")
	}

	modelID := req.Model
	if modelID == "" {
		modelID = dashScopeVideoModels[0].ID
	}

	input := dashScopeVideoInput{
		Prompt: req.Prompt,
	}

	// 根据模式设置输入
	switch req.Mode {
	case "first-frame", "first-last-frame":
		if req.FirstFrame != "" {
			input.ImageURL = "data:image/png;base64," + req.FirstFrame
		}
	case "text-to-video":
		// 纯文生视频，无需图片
	default:
		if len(req.ReferenceImages) > 0 {
			for _, img := range req.ReferenceImages {
				input.ReferenceImages = append(input.ReferenceImages, "data:image/png;base64,"+img)
			}
		}
	}

	// 设置参数
	params := dashScopeVideoParams{
		Ratio:         req.Ratio,
		Resolution:    req.Resolution,
		Duration:      req.Duration,
		GenerateAudio: req.GenerateAudio,
		Watermark:     false,
	}

	if params.Ratio == "" {
		params.Ratio = "16:9"
	}
	if params.Resolution == "" {
		params.Resolution = "720p"
	}
	if params.Duration <= 0 || params.Duration < 4 {
		params.Duration = 5
	}
	if params.Duration > 30 {
		params.Duration = 30
	}

	reqBody := dashScopeVideoRequest{
		Model:      modelID,
		Input:      input,
		Parameters: params,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		log.Printf("[DashScopeVideo] 错误: 请求体序列化失败 - %v", err)
		return nil, err
	}

	log.Printf("[DashScopeVideo] 创建视频任务: model=%s, mode=%s, resolution=%s, ratio=%s, duration=%d, audio=%v",
		modelID, req.Mode, params.Resolution, params.Ratio, params.Duration, params.GenerateAudio)

	client := &http.Client{Timeout: 60 * time.Second}
	httpReq, err := http.NewRequest("POST", dashScopeAPIEndpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := client.Do(httpReq)
	if err != nil {
		log.Printf("[DashScopeVideo] 请求失败: %v", err)
		return nil, fmt.Errorf("生成失败: %s", sanitizeHTTPError(err))
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		log.Printf("[DashScopeVideo] API返回错误: status=%d, body=%s", resp.StatusCode, string(body))
		return nil, fmt.Errorf("生成失败 (状态码 %d)", resp.StatusCode)
	}

	var result dashScopeVideoResponse
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("[DashScopeVideo] 解析响应失败: %v, body=%s", err, string(body))
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.Error != nil {
		log.Printf("[DashScopeVideo] 任务创建失败: code=%s, message=%s", result.Error.Code, result.Error.Message)
		return nil, fmt.Errorf("创建任务失败: %s", result.Error.Message)
	}

	if result.Output == nil || result.Output.TaskID == "" {
		log.Printf("[DashScopeVideo] 响应中没有任务ID, body=%s", string(body))
		return nil, fmt.Errorf("创建任务失败: 未获取到任务ID")
	}

	log.Printf("[DashScopeVideo] 任务创建成功: task_id=%s", result.Output.TaskID)

	return &VideoTaskResult{
		TaskID: result.Output.TaskID,
		Status: result.Output.Status,
	}, nil
}

// GetVideoTaskStatus 查询视频任务状态
func (d *DashScopeVideoProvider) GetVideoTaskStatus(taskID string) (*VideoTaskStatusResponse, error) {
	apiKey := config.GetDashScopeAPIKey()
	if apiKey == "" {
		return nil, fmt.Errorf("服务未配置，请联系管理员")
	}

	url := dashScopeAPIEndpoint + "/" + taskID

	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[DashScopeVideo] 查询任务失败: %v", err)
		return nil, fmt.Errorf("查询失败: %s", sanitizeHTTPError(err))
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		log.Printf("[DashScopeVideo] 查询任务返回错误: status=%d, body=%s", resp.StatusCode, string(body))
		return nil, fmt.Errorf("查询任务返回错误: %s", string(body))
	}

	var result dashScopeTaskResponse
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("[DashScopeVideo] 解析任务状态失败: %v", err)
		return nil, fmt.Errorf("解析任务状态失败: %w", err)
	}

	log.Printf("[DashScopeVideo] 任务状态: task_id=%s, status=%s", taskID, result.Output.Status)

	response := &VideoTaskStatusResponse{
		TaskID: taskID,
		Status: result.Output.Status,
	}

	if result.Output != nil {
		response.VideoURL = result.Output.VideoURL
	}

	if result.Error != nil {
		response.ErrorCode = result.Error.Code
		response.ErrorMessage = result.Error.Message
	}

	// 转换状态
	switch response.Status {
	case "PENDING":
		response.Status = "queued"
	case "RUNNING":
		response.Status = "running"
	case "SUCCEEDED":
		response.Status = "succeeded"
	case "FAILED":
		response.Status = "failed"
	}

	// 保存原始响应
	rawResp := make(map[string]interface{})
	json.Unmarshal(body, &rawResp)
	response.RawResponse = rawResp

	return response, nil
}

// init 注册阿里云DashScope视频Provider
func init() {
	RegisterVideoProvider("dashscope", NewDashScopeVideoProvider())
}
