package provider

import (
	"errors"
	"fmt"
	"log"
	"net/url"
)

// sanitizeHTTPError 从 HTTP 请求错误中提取根因，去除包含敏感信息（如 API 密钥）的完整 URL
func sanitizeHTTPError(err error) string {
	// 逐层 Unwrap 取最内层错误，Go 的 http 错误链: url.Error -> 具体原因
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err.Error()
	}
	return err.Error()
}

// ImageGenerator 图像生成器通用接口
type ImageGenerator interface {
	// GenerateImage 生成图像
	GenerateImage(prompt string, opts ImageOptions) (*ImageResult, error)
	// Name 返回模型显示名称
	Name() string
	// ID 返回模型唯一标识
	ID() string
	// Provider 返回提供商名称
	Provider() string
	// IsAvailable 检查服务是否可用（API Key 是否配置）
	IsAvailable() bool
}

// MultiImageGenerator 多图生成器接口（电商中心使用）
type MultiImageGenerator interface {
	ImageGenerator
	// GenerateMultiImage 多图生成（多图生组图）
	// inputImages: 输入图片列表（Base64格式）
	// outputCount: 期望输出的图片数量
	GenerateMultiImage(prompt string, inputImages []string, outputCount int, opts ImageOptions) (*MultiImageResult, error)
	// SupportsMultiImage 是否支持多图生成
	SupportsMultiImage() bool
}

// ImageOptions 通用图像生成选项
type ImageOptions struct {
	AspectRatio string   // 宽高比: "1:1", "16:9", "9:16", "4:3", "3:4"
	ImageSize   string   // 图像尺寸: "1K", "2K", "4K"
	InputImages []string // 输入图像的 Base64 数据列表（用于图片编辑）
	MaskImage   string   // Base64 mask 图片（用于局部重绘 inpainting）
}

// ImageResult 单图像生成结果
type ImageResult struct {
	Data     string // Base64 编码的图像数据
	MimeType string // 图像 MIME 类型
}

// MultiImageResult 多图像生成结果
type MultiImageResult struct {
	Images   []ImageResult // 多张图像结果
	MimeType string        // 图像 MIME 类型
}

// ModelInfo 模型信息（用于前端展示）
type ModelInfo struct {
	ID          string `json:"id"`          // 模型唯一标识
	Name        string `json:"name"`        // 模型显示名称
	Provider    string `json:"provider"`    // 提供商: gemini, volcengine
	Description string `json:"description"` // 模型描述
	Category    string `json:"category"`    // 模型分类
	Available   bool   `json:"available"`   // 是否可用
}

// 已注册的模型
var models = make(map[string]ImageGenerator)

// Register 注册一个图像生成模型
func Register(id string, generator ImageGenerator) {
	log.Printf("[DEBUG] Registering model: id=%s, name=%s, provider=%s", id, generator.Name(), generator.Provider())
	models[id] = generator
	log.Printf("[DEBUG] Model registered successfully: id=%s, total_models=%d", id, len(models))
}

// Get 获取指定的图像生成模型
func Get(id string) (ImageGenerator, error) {
	log.Printf("provider.Get: trying to get model %s", id)

	if g, ok := models[id]; ok {
		log.Printf("provider.Get: found model %s, checking availability...", id)
		available := g.IsAvailable()
		log.Printf("provider.Get: model %s available: %v", id, available)
		if !available {
			return nil, fmt.Errorf("模型 %s 未配置或不可用", id)
		}
		return g, nil
	}

	log.Printf("provider.Get: model %s not found in registered models", id)
	log.Printf("provider.Get: registered models:")
	for mid := range models {
		log.Printf("  - %s", mid)
	}

	return nil, fmt.Errorf("未知的图像生成模型: %s", id)
}

// GetDefault 获取默认的图像生成模型
func GetDefault() (ImageGenerator, error) {
	// 默认优先级：Nanobanana Pro 优先，Seedream-4.5 备选
	priority := []string{"gemini-3-pro-image-preview", "doubao-seedream-4-5"}
	for _, id := range priority {
		if g, ok := models[id]; ok && g.IsAvailable() {
			return g, nil
		}
	}
	return nil, fmt.Errorf("没有可用的图像生成模型")
}

// modelOrder 定义模型在列表中的显示顺序
var modelOrder = []string{
	// 图片模型
	"gemini-3.1-flash-image-preview",
	"gemini-3-pro-image-preview",
	"doubao-seedream-5-0-260128",
	"doubao-seedream-5-0-lite",
	"doubao-seedream-4-5",
	"doubao-seedream-4-5-lite",
	// 视频模型
	"doubao-seedance-2-0-pro-251215",
	"doubao-seedance-2-0-260128",
	"doubao-seedance-2-0-fast-260128",
	"doubao-seedance-1-5-pro-251215",
	"veo-3.1-generate-preview",
	"happyhorse-1.0-t2v",
	"happyhorse-1.0-i2v",
	"happyhorse-1.0-r2v",
	"happyhorse-1.0-video-edit",
	"wan2.7-t2v",
	"wan2.7-i2v",
}

// ListAvailable 列出所有模型信息（按 modelOrder 排序）
func ListAvailable() []ModelInfo {
	log.Printf("[DEBUG] ListAvailable: Starting model listing process")
	log.Printf("[DEBUG] ListAvailable: Registered image models count: %d", len(models))
	log.Printf("[DEBUG] ListAvailable: Registered video providers count: %d", len(videoProviderRegistry))

	var result []ModelInfo
	seen := make(map[string]bool)

	// 按指定顺序添加图像模型
	log.Printf("[DEBUG] ListAvailable: Processing image models in modelOrder...")
	for _, id := range modelOrder {
		if g, ok := models[id]; ok {
			available := g.IsAvailable()
			log.Printf("[DEBUG] ListAvailable: Found image model - ID=%s, Name=%s, Provider=%s, Available=%v",
				id, g.Name(), g.Provider(), available)
			result = append(result, ModelInfo{
				ID:          id,
				Name:        g.Name(),
				Provider:    g.Provider(),
				Description: "",
				Category:    "text-to-image",
				Available:   available,
			})
			seen[id] = true
		} else {
			log.Printf("[DEBUG] ListAvailable: Image model %s not found in registered models", id)
		}
	}

	// 追加未在 modelOrder 中的图像模型
	log.Printf("[DEBUG] ListAvailable: Processing remaining unordered image models...")
	for id, g := range models {
		if seen[id] {
			continue
		}
		available := g.IsAvailable()
		log.Printf("[DEBUG] ListAvailable: Found unordered image model - ID=%s, Name=%s, Provider=%s, Available=%v",
			id, g.Name(), g.Provider(), available)
		result = append(result, ModelInfo{
			ID:          id,
			Name:        g.Name(),
			Provider:    g.Provider(),
			Description: "",
			Category:    "text-to-image",
			Available:   available,
		})
		seen[id] = true
	}

	// 追加视频模型列表（来自 videoProviderRegistry），避免重复
	log.Printf("[DEBUG] ListAvailable: Processing video models...")
	for _, v := range videoProviderRegistry {
		providerName := v.GetProviderName()
		providerAvailable := v.IsAvailable()
		log.Printf("[DEBUG] ListAvailable: Video provider %s available: %v", providerName, providerAvailable)

		if !providerAvailable {
			continue
		}

		videoModels := v.GetSupportedModels()
		log.Printf("[DEBUG] ListAvailable: Video provider %s has %d models", providerName, len(videoModels))

		for _, vm := range videoModels {
			if seen[vm.ID] {
				log.Printf("[DEBUG] ListAvailable: Video model %s already listed, skipping", vm.ID)
				continue
			}
			log.Printf("[DEBUG] ListAvailable: Adding video model - ID=%s, Name=%s, Provider=%s, Category=%s, Description=%s",
				vm.ID, vm.Name, vm.Provider, vm.Category, vm.Description)
			result = append(result, ModelInfo{
				ID:          vm.ID,
				Name:        vm.Name,
				Provider:    vm.Provider,
				Description: vm.Description,
				Category:    vm.Category,
				Available:   true,
			})
			seen[vm.ID] = true
		}
	}

	log.Printf("[DEBUG] ListAvailable: Completed, total models returned: %d", len(result))
	return result
}
