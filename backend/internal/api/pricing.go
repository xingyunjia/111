package api

import (
	"net/http"

	"google-ai-proxy/internal/provider"

	"github.com/gin-gonic/gin"
)

// Model IDs
const (
	ModelNanobanana      = "gemini-3-pro-image-preview"
	ModelNanobanana2     = "gemini-3.1-flash-image-preview"
	ModelSeedream45      = "doubao-seedream-4-5"
	ModelSeedream45Lite  = "doubao-seedream-4-5-lite"
	ModelSeedream50      = "doubao-seedream-5-0-260128"
	ModelSeedream50Lite  = "doubao-seedream-5-0-lite"
	ModelSeedance15      = "doubao-seedance-1-5-pro-251215"
	ModelSeedance20      = "doubao-seedance-2-0-pro-251215"
	ModelSeedance20Reg   = "doubao-seedance-2-0-260128"
	ModelSeedance20Fast  = "doubao-seedance-2-0-fast-260128"
	ModelVeo31           = "veo-3.1-generate-preview"
	ModelHappyHorse1T2V  = "happyhorse-1.0-t2v"
	ModelHappyHorse1I2V  = "happyhorse-1.0-i2v"
	ModelHappyHorse1R2V  = "happyhorse-1.0-r2v"
	ModelHappyHorse1Edit = "happyhorse-1.0-video-edit"
	ModelWan27T2V        = "wan2.7-t2v"
	ModelWan27I2V        = "wan2.7-i2v"
)

var ModelDisplayNames = map[string]string{
	ModelNanobanana:              "🍌 Nanobanana Pro",
	ModelNanobanana2:             "🍌 Nanobanana 2",
	ModelSeedream45:              "Seedream-4.5",
	ModelSeedream45Lite:          "Seedream-4.5 Lite",
	ModelSeedream50:              "Seedream-5.0",
	ModelSeedream50Lite:          "Seedream-5.0 Lite",
	ModelSeedance15:              "Seedance-1.5",
	ModelSeedance20:              "Seedance-2.0 Pro",
	ModelSeedance20Reg:           "Seedance-2.0",
	ModelSeedance20Fast:          "Seedance-2.0 Fast",
	ModelVeo31:                   "Veo 3.1",
	ModelHappyHorse1T2V:          "HappyHorse T2V",
	ModelHappyHorse1I2V:          "HappyHorse I2V",
	ModelHappyHorse1R2V:          "HappyHorse R2V",
	ModelHappyHorse1Edit:         "HappyHorse Video Edit",
	ModelWan27T2V:                "万相2.7 T2V",
	ModelWan27I2V:                "万相2.7 I2V",
	"doubao-seedream-4-5-251128": "Seedream-4.5 (旧版)",
	"wan2.7-r2v":                 "万相2.7 R2V",
	"wan2.7-videoedit":           "万相2.7 VideoEdit",
	"wan2.6-t2i":                 "万相2.6 T2I",
	// DashScope 独有模型
	"wan2.6-i2v-flash":          "阿里云 Wan 2.6 Flash",
	"wanx-poster-generation-v1": "阿里云 WanX 海报",
	"wan2.5-t2v-preview":        "阿里云 Wan 2.5 T2V",
	"wan2.2-i2v-plus":           "阿里云 Wan 2.2 I2V Plus",
	"wan2.5-i2v-preview":        "阿里云 Wan 2.5 I2V",
}

func GetModelDisplayName(model string) string {
	if name, ok := ModelDisplayNames[model]; ok {
		return name
	}
	return model
}

// ImagePricingConfig image generation pricing
// 1 CNY = 100 credits (diamonds)
var ImagePricingConfig = map[string]map[string]int{
	ModelNanobanana: {
		"1K": 100,
		"2K": 120,
		"4K": 200,
	},
	ModelNanobanana2: {
		"0.5K": 30,
		"1K":   60,
		"2K":   80,
		"4K":   120,
	},
	ModelSeedream45: {
		"2K": 60,
		"4K": 100,
	},
	ModelSeedream45Lite: {
		"2K": 40,
		"4K": 60,
	},
	ModelSeedream50: {
		"2K": 80,
		"4K": 140,
	},
	ModelSeedream50Lite: {
		"2K": 50,
		"4K": 80,
	},
}

// VideoPricingConfig video generation pricing.
// Actual deduction is performed by provider.CalculateCredits.
var VideoPricingConfig = struct {
	BasePerSecond   map[string]int
	AudioMultiplier float64
}{
	BasePerSecond: map[string]int{
		"480p":  60,
		"720p":  100,
		"1080p": 160,
	},
	AudioMultiplier: 1.2,
}

// DefaultEcommerceModel ecommerce uses image model pricing
const DefaultEcommerceModel = ModelSeedream50

// GetImageCredits returns image generation credits
func GetImageCredits(model, size string) int {
	modelPricing, ok := ImagePricingConfig[model]
	if !ok {
		return 10
	}

	credits, ok := modelPricing[size]
	if !ok {
		maxCredits := 0
		for _, v := range modelPricing {
			if v > maxCredits {
				maxCredits = v
			}
		}
		if maxCredits > 0 {
			return maxCredits
		}
		return 10
	}
	return credits
}

// GetEcommerceCredits returns ecommerce credits
func GetEcommerceCredits(size string, count int) int {
	creditsPerImage := GetImageCredits(DefaultEcommerceModel, size)
	return creditsPerImage * count
}

// sizeDescriptions image size -> pixel description
var sizeDescriptions = map[string]string{
	"0.5K": "512x512",
	"1K":   "1024x1024",
	"2K":   "2048x2048",
	"4K":   "4096x4096",
}

// modelDescriptions image model descriptions
var modelDescriptions = map[string]string{
	ModelNanobanana:  "基于 Gemini 3 Pro",
	ModelNanobanana2: "基于 Gemini 3.1 Flash",
	ModelSeedream45:  "谷歌图像模型",
}

// GetPricing returns complete pricing config
func GetPricing(c *gin.Context) {
	var imageList []gin.H
	for model, sizes := range ImagePricingConfig {
		var prices []gin.H
		// sorted keys for consistent output
		sizeOrder := []string{"0.5K", "1K", "2K", "4K"}
		for _, size := range sizeOrder {
			credits, ok := sizes[size]
			if !ok {
				continue
			}
			desc := sizeDescriptions[size]
			if desc == "" {
				desc = size
			}
			prices = append(prices, gin.H{
				"size":        size,
				"credits":     credits,
				"description": desc,
			})
		}
		desc := modelDescriptions[model]
		if desc == "" {
			desc = ""
		}
		imageList = append(imageList, gin.H{
			"model":       model,
			"model_name":  GetModelDisplayName(model),
			"description": desc,
			"prices":      prices,
		})
	}

	pricing := gin.H{
		"image": imageList,
		"video": gin.H{
			"base_per_second":     VideoPricingConfig.BasePerSecond,
			"audio_multiplier":    VideoPricingConfig.AudioMultiplier,
			"veo_base_per_second": provider.VeoCreditsPerSecond,
		},
		"ecommerce": gin.H{
			"model":      DefaultEcommerceModel,
			"model_name": GetModelDisplayName(DefaultEcommerceModel),
			"prices":     ImagePricingConfig[DefaultEcommerceModel],
		},
		"exchange_rate": "1=100",
	}

	c.JSON(http.StatusOK, pricing)
}
