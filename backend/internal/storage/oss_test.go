package storage

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsLocalStorage(t *testing.T) {
	// 测试本地存储模式
	os.Setenv("USE_LOCAL_STORAGE", "true")
	InitOSS()
	assert.True(t, IsLocalStorage())

	// 测试 OSS 存储模式
	os.Setenv("USE_LOCAL_STORAGE", "false")
	useLocalStorage = false // Reset
	assert.False(t, IsLocalStorage())
}

func TestGetLocalStoragePath(t *testing.T) {
	// 测试默认路径
	os.Setenv("USE_LOCAL_STORAGE", "true")
	os.Setenv("LOCAL_STORAGE_PATH", "")
	InitOSS()
	assert.Equal(t, "./uploads", GetLocalStoragePath())

	// 测试自定义路径
	os.Setenv("LOCAL_STORAGE_PATH", "./test-uploads")
	InitOSS()
	assert.Equal(t, "./test-uploads", GetLocalStoragePath())
}

func TestBuildPublicURL(t *testing.T) {
	// 测试使用自定义域名
	publicDomain = "cdn.example.com"
	result := buildPublicURL("images/test.png")
	assert.Equal(t, "https://cdn.example.com/images/test.png", result)

	// 测试使用 bucket 和 endpoint
	publicDomain = ""
	os.Setenv("OSS_ENDPOINT", "oss-cn-hangzhou.aliyuncs.com")
	bucketName = "test-bucket"
	result = buildPublicURL("images/test.png")
	assert.Equal(t, "https://test-bucket.oss-cn-hangzhou.aliyuncs.com/images/test.png", result)
}

func TestUploadBase64Image_LocalStorage(t *testing.T) {
	// 设置本地存储模式
	testStoragePath := "./test-storage"
	os.Setenv("USE_LOCAL_STORAGE", "true")
	os.Setenv("LOCAL_STORAGE_PATH", testStoragePath)
	InitOSS()

	// 清理测试目录
	defer os.RemoveAll(testStoragePath)

	// 准备测试图片数据（小尺寸 PNG）
	testImageData := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x10, 0x00, 0x00, 0x00, 0x10, 0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4, 0x89, 0x00, 0x00, 0x00, 0x0A, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9C, 0x62, 0x08, 0x02, 0x00, 0x00, 0x05, 0x00, 0x01, 0x0D, 0x0A, 0x2D, 0xB4, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4E, 0x44, 0xAE, 0x42, 0x60, 0x82}
	base64Data := base64.StdEncoding.EncodeToString(testImageData)

	// 测试上传图片
	url, err := UploadBase64Image(base64Data, "test-user", "test-dir")
	assert.Nil(t, err)
	assert.NotEmpty(t, url)
	assert.Contains(t, url, "/uploads/test-dir/")
	assert.True(t, strings.HasSuffix(url, ".png"))

	// 验证文件是否存在（使用测试目录路径）
	filename := filepath.Base(url)
	localPath := filepath.Join(testStoragePath, "test-dir", filename)
	_, err = os.Stat(localPath)
	assert.Nil(t, err)
}

func TestUploadImageData_LocalStorage(t *testing.T) {
	// 设置本地存储模式
	testStoragePath := "./test-storage-data"
	os.Setenv("USE_LOCAL_STORAGE", "true")
	os.Setenv("LOCAL_STORAGE_PATH", testStoragePath)
	InitOSS()

	// 清理测试目录
	defer os.RemoveAll(testStoragePath)

	// 准备测试图片数据
	testImageData := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x10, 0x00, 0x00, 0x00, 0x10, 0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4, 0x89, 0x00, 0x00, 0x00, 0x0A, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9C, 0x62, 0x08, 0x02, 0x00, 0x00, 0x05, 0x00, 0x01, 0x0D, 0x0A, 0x2D, 0xB4, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4E, 0x44, 0xAE, 0x42, 0x60, 0x82}

	// 测试上传图片数据
	url, err := UploadImageData(testImageData, "test-user-2", "data-dir")
	assert.Nil(t, err)
	assert.NotEmpty(t, url)
	assert.Contains(t, url, "/uploads/data-dir/")

	// 验证文件是否存在（使用测试目录路径）
	filename := filepath.Base(url)
	localPath := filepath.Join(testStoragePath, "data-dir", filename)
	_, err = os.Stat(localPath)
	assert.Nil(t, err)
}

func TestUploadVideoData_LocalStorage(t *testing.T) {
	// 设置本地存储模式
	testStoragePath := "./test-video-storage"
	os.Setenv("USE_LOCAL_STORAGE", "true")
	os.Setenv("LOCAL_STORAGE_PATH", testStoragePath)
	InitOSS()

	// 清理测试目录
	defer os.RemoveAll(testStoragePath)

	// 准备测试视频数据（dummy data）
	testVideoData := []byte("test video data content")

	// 测试上传视频
	url, err := UploadVideoData(testVideoData, "user123", "mp4")
	assert.Nil(t, err)
	assert.NotEmpty(t, url)
	assert.Contains(t, url, "/uploads/userupload/videos/user123/")
	assert.True(t, strings.HasSuffix(url, ".mp4"))

	// 验证文件是否存在（使用测试目录路径）
	filename := filepath.Base(url)
	localPath := filepath.Join(testStoragePath, "userupload", "videos", "user123", filename)
	_, err = os.Stat(localPath)
	assert.Nil(t, err)
}

func TestUploadVideoData_EmptyData(t *testing.T) {
	// 设置本地存储模式
	os.Setenv("USE_LOCAL_STORAGE", "true")
	os.Setenv("LOCAL_STORAGE_PATH", "./test-video-empty")
	InitOSS()

	// 测试空数据
	_, err := UploadVideoData([]byte{}, "user123", "mp4")
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "empty")
}

func TestUploadVideoData_InvalidExtension(t *testing.T) {
	// 设置本地存储模式
	os.Setenv("USE_LOCAL_STORAGE", "true")
	os.Setenv("LOCAL_STORAGE_PATH", "./test-video-ext")
	InitOSS()

	// 清理测试目录
	defer os.RemoveAll("./test-video-ext")

	testVideoData := []byte("test video data")

	// 测试不带点的扩展名
	url, err := UploadVideoData(testVideoData, "user123", "mov")
	assert.Nil(t, err)
	assert.True(t, strings.HasSuffix(url, ".mov"))

	// 测试带点的扩展名
	url, err = UploadVideoData(testVideoData, "user123", ".avi")
	assert.Nil(t, err)
	assert.True(t, strings.HasSuffix(url, ".avi"))

	// 测试空扩展名（默认 mp4）
	url, err = UploadVideoData(testVideoData, "user123", "")
	assert.Nil(t, err)
	assert.True(t, strings.HasSuffix(url, ".mp4"))
}

func TestInitOSS_LocalStorage(t *testing.T) {
	// 清理可能存在的测试目录
	os.RemoveAll("./test-init-storage")

	// 设置本地存储模式
	os.Setenv("USE_LOCAL_STORAGE", "true")
	os.Setenv("LOCAL_STORAGE_PATH", "./test-init-storage")

	err := InitOSS()
	assert.Nil(t, err)

	// 验证目录是否创建
	dirs := []string{
		"./test-init-storage/images",
		"./test-init-storage/videos",
		"./test-init-storage/userupload/images",
		"./test-init-storage/userupload/videos",
	}

	for _, dir := range dirs {
		_, err := os.Stat(dir)
		assert.Nil(t, err, "Directory should exist: %s", dir)
	}

	// 清理测试目录
	os.RemoveAll("./test-init-storage")
}

func TestInitOSS_OSSWithoutConfig(t *testing.T) {
	// 设置为 OSS 模式但不提供配置
	os.Setenv("USE_LOCAL_STORAGE", "false")
	os.Setenv("OSS_ENDPOINT", "")
	os.Setenv("OSS_REGION", "")
	os.Setenv("OSS_BUCKET_NAME", "")

	err := InitOSS()
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "缺少必要的 OSS 配置")
}

func TestUploadBase64Image_InvalidBase64(t *testing.T) {
	// 设置本地存储模式
	os.Setenv("USE_LOCAL_STORAGE", "true")
	os.Setenv("LOCAL_STORAGE_PATH", "./test-invalid-base64")
	InitOSS()

	// 测试无效的 base64 数据
	_, err := UploadBase64Image("invalid-base64!!!", "user123", "test")
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "解码失败")
}

func TestUploadImageData_CreateDirectory(t *testing.T) {
	// 设置本地存储模式
	os.Setenv("USE_LOCAL_STORAGE", "true")
	os.Setenv("LOCAL_STORAGE_PATH", "./test-create-dir")
	InitOSS()

	// 清理测试目录
	defer os.RemoveAll("./test-create-dir")

	testImageData := []byte("test image data")

	// 测试多层目录创建
	url, err := UploadImageData(testImageData, "user123", "deep/nested/directory")
	assert.Nil(t, err)
	assert.Contains(t, url, "/uploads/deep/nested/directory/")

	// 验证目录是否创建
	localPath := filepath.Join("./test-create-dir", "deep", "nested", "directory")
	_, err = os.Stat(localPath)
	assert.Nil(t, err)
}