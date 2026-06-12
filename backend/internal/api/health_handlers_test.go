package api

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCalculateUptime(t *testing.T) {
	tests := []struct {
		name     string
		uptime   time.Duration
		expected string
	}{
		{"seconds only", 30 * time.Second, "30秒"},
		{"minutes and seconds", 1*time.Minute + 30*time.Second, "1分钟 30秒"},
		{"hours minutes seconds", 1*time.Hour + 30*time.Minute + 15*time.Second, "1小时 30分钟 15秒"},
		{"days hours minutes seconds", 2*24*time.Hour + 5*time.Hour + 10*time.Minute + 5*time.Second, "2天 5小时 10分钟 5秒"},
		{"just minutes", 45 * time.Minute, "45分钟 0秒"},
		{"just hours", 3 * time.Hour, "3小时 0分钟 0秒"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			startTimeMu.Lock()
			startTime = time.Now().Add(-tt.uptime)
			startTimeMu.Unlock()

			result := calculateUptime()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDetermineOverallStatus(t *testing.T) {
	tests := []struct {
		name       string
		components ComponentStatus
		expected   string
	}{
		{"all healthy", ComponentStatus{
			Database: DBStatus{Status: "connected"},
			Providers: ProviderStatus{Gemini: true, Volcengine: true, DashScope: true},
			Storage:   StorageStatus{Status: "enabled"},
		}, "healthy"},
		{"database disconnected", ComponentStatus{
			Database: DBStatus{Status: "disconnected"},
			Providers: ProviderStatus{Gemini: true, Volcengine: true, DashScope: true},
			Storage:   StorageStatus{Status: "enabled"},
		}, "unhealthy"},
		{"no providers available", ComponentStatus{
			Database: DBStatus{Status: "connected"},
			Providers: ProviderStatus{Gemini: false, Volcengine: false, DashScope: false},
			Storage:   StorageStatus{Status: "enabled"},
		}, "degraded"},
		{"storage disabled", ComponentStatus{
			Database: DBStatus{Status: "connected"},
			Providers: ProviderStatus{Gemini: true, Volcengine: false, DashScope: false},
			Storage:   StorageStatus{Status: "disabled"},
		}, "degraded"},
		{"storage fallback", ComponentStatus{
			Database: DBStatus{Status: "connected"},
			Providers: ProviderStatus{Gemini: true, Volcengine: false, DashScope: false},
			Storage:   StorageStatus{Status: "fallback"},
		}, "healthy"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := determineOverallStatus(tt.components)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetEnvironment(t *testing.T) {
	result := getEnvironment()
	assert.NotEmpty(t, result)
}

func TestGetEnv(t *testing.T) {
	result := getEnv("NON_EXISTENT_KEY", "fallback")
	assert.Equal(t, "fallback", result)
}

func TestHealthStatusStruct(t *testing.T) {
	status := HealthStatus{
		Status:      "healthy",
		Timestamp:   time.Now(),
		Uptime:      "1小时 30分钟",
		Version:     "1.0.0",
		Environment: "production",
		System: SystemInfo{
			GoVersion: "go1.25.0",
			OS:        "linux",
			Arch:      "amd64",
			CPUs:      4,
		},
		Components: ComponentStatus{
			Database: DBStatus{
				Status:  "connected",
				Message: "连接正常",
				Latency: "10ms",
			},
		},
	}

	assert.Equal(t, "healthy", status.Status)
	assert.Equal(t, "1.0.0", status.Version)
	assert.Equal(t, "connected", status.Components.Database.Status)
}

func TestDBStatusStruct(t *testing.T) {
	dbStatus := DBStatus{
		Status:  "connected",
		Message: "连接正常",
		Latency: "5ms",
	}

	assert.Equal(t, "connected", dbStatus.Status)
	assert.Equal(t, "连接正常", dbStatus.Message)
	assert.Equal(t, "5ms", dbStatus.Latency)
}

func TestProviderStatusStruct(t *testing.T) {
	providerStatus := ProviderStatus{
		Gemini:       true,
		Volcengine:   false,
		DashScope:    true,
		VideoEnabled: true,
	}

	assert.True(t, providerStatus.Gemini)
	assert.False(t, providerStatus.Volcengine)
	assert.True(t, providerStatus.DashScope)
	assert.True(t, providerStatus.VideoEnabled)
}