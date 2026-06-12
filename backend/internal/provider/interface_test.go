package provider

import (
	"errors"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRegisterAndGetModel(t *testing.T) {
	originalModels := make(map[string]ImageGenerator)
	for k, v := range models {
		originalModels[k] = v
	}

	models = make(map[string]ImageGenerator)

	defer func() {
		models = originalModels
	}()

	testModel := &mockGenerator{id: "test-model", name: "Test Model", provider: "test", available: true}
	Register("test-model", testModel)

	result, err := Get("test-model")
	assert.Nil(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Test Model", result.Name())
	assert.Equal(t, "test", result.Provider())

	result, err = Get("non-existent")
	assert.NotNil(t, err)
	assert.Nil(t, result)
}

func TestGetWithUnavailableModel(t *testing.T) {
	originalModels := make(map[string]ImageGenerator)
	for k, v := range models {
		originalModels[k] = v
	}

	models = make(map[string]ImageGenerator)

	defer func() {
		models = originalModels
	}()

	unavailableModel := &mockGenerator{id: "unavailable-model", name: "Unavailable", provider: "test", available: false}
	Register("unavailable-model", unavailableModel)

	result, err := Get("unavailable-model")
	assert.NotNil(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "未配置或不可用")
}

func TestGetDefault(t *testing.T) {
	originalModels := make(map[string]ImageGenerator)
	for k, v := range models {
		originalModels[k] = v
	}

	models = make(map[string]ImageGenerator)

	defer func() {
		models = originalModels
	}()

	models["gemini-3-pro-image-preview"] = &mockGenerator{id: "gemini-3-pro-image-preview", name: "Nanobanana Pro", provider: "gemini", available: true}
	models["doubao-seedream-4-5"] = &mockGenerator{id: "doubao-seedream-4-5", name: "Seedream-4.5", provider: "volcengine", available: true}

	result, err := GetDefault()
	assert.Nil(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Nanobanana Pro", result.Name())
}

func TestGetDefaultNoAvailable(t *testing.T) {
	originalModels := make(map[string]ImageGenerator)
	for k, v := range models {
		originalModels[k] = v
	}

	models = make(map[string]ImageGenerator)

	defer func() {
		models = originalModels
	}()

	result, err := GetDefault()
	assert.NotNil(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "没有可用的图像生成模型")
}

func TestListAvailable(t *testing.T) {
	originalModels := make(map[string]ImageGenerator)
	for k, v := range models {
		originalModels[k] = v
	}

	models = make(map[string]ImageGenerator)
	models["model1"] = &mockGenerator{id: "model1", name: "Model 1", provider: "provider1", available: true}
	models["model2"] = &mockGenerator{id: "model2", name: "Model 2", provider: "provider2", available: true}

	defer func() {
		models = originalModels
	}()

	result := ListAvailable()
	assert.NotEmpty(t, result)

	found := false
	for _, m := range result {
		if m.ID == "model1" {
			found = true
			assert.Equal(t, "Model 1", m.Name)
			assert.Equal(t, "provider1", m.Provider)
			assert.Equal(t, "text-to-image", m.Category)
			assert.True(t, m.Available)
		}
	}
	assert.True(t, found, "model1 should be in the result")
}

func TestListAvailableEmpty(t *testing.T) {
	originalModels := make(map[string]ImageGenerator)
	for k, v := range models {
		originalModels[k] = v
	}

	models = make(map[string]ImageGenerator)

	defer func() {
		models = originalModels
	}()

	result := ListAvailable()
	assert.Empty(t, result)
}

func TestSanitizeHTTPError(t *testing.T) {
	baseErr := errors.New("connection refused")
	urlErr := &url.Error{Op: "Get", URL: "https://api.example.com/v1/generate?key=secret123", Err: baseErr}

	result := sanitizeHTTPError(urlErr)
	assert.Equal(t, "connection refused", result)
	assert.NotContains(t, result, "secret123")
	assert.NotContains(t, result, "key=")
}

func TestSanitizeHTTPErrorNonURL(t *testing.T) {
	baseErr := errors.New("some generic error")

	result := sanitizeHTTPError(baseErr)
	assert.Equal(t, "some generic error", result)
}

func TestModelInfoStruct(t *testing.T) {
	modelInfo := ModelInfo{
		ID:          "test-model",
		Name:        "Test Model",
		Provider:    "test-provider",
		Description: "A test model",
		Category:    "text-to-image",
		Available:   true,
	}

	assert.Equal(t, "test-model", modelInfo.ID)
	assert.Equal(t, "Test Model", modelInfo.Name)
	assert.Equal(t, "test-provider", modelInfo.Provider)
	assert.Equal(t, "A test model", modelInfo.Description)
	assert.Equal(t, "text-to-image", modelInfo.Category)
	assert.True(t, modelInfo.Available)
}

func TestImageOptionsStruct(t *testing.T) {
	opts := ImageOptions{
		AspectRatio: "16:9",
		ImageSize:   "2K",
		InputImages: []string{"base64image1", "base64image2"},
		MaskImage:   "base64mask",
	}

	assert.Equal(t, "16:9", opts.AspectRatio)
	assert.Equal(t, "2K", opts.ImageSize)
	assert.Len(t, opts.InputImages, 2)
	assert.Equal(t, "base64mask", opts.MaskImage)
}

func TestImageResultStruct(t *testing.T) {
	result := ImageResult{
		Data:     "base64data",
		MimeType: "image/png",
	}

	assert.Equal(t, "base64data", result.Data)
	assert.Equal(t, "image/png", result.MimeType)
}

type mockGenerator struct {
	id       string
	name     string
	provider string
	available bool
}

func (m *mockGenerator) GenerateImage(prompt string, opts ImageOptions) (*ImageResult, error) {
	return nil, nil
}

func (m *mockGenerator) Name() string {
	return m.name
}

func (m *mockGenerator) Provider() string {
	return m.provider
}

func (m *mockGenerator) ID() string {
	return m.id
}

func (m *mockGenerator) IsAvailable() bool {
	return m.available
}

func (m *mockGenerator) GenerateMultiImage(prompt string, inputImages []string, outputCount int, opts ImageOptions) (*MultiImageResult, error) {
	return nil, nil
}

func (m *mockGenerator) SupportsMultiImage() bool {
	return true
}