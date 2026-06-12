package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"google-ai-proxy/internal/api"
	adminapi "google-ai-proxy/internal/api/admin"
	"google-ai-proxy/internal/auth"
	"google-ai-proxy/internal/config"
	"google-ai-proxy/internal/db"
	"google-ai-proxy/internal/email"
	_ "google-ai-proxy/internal/provider"
	"google-ai-proxy/internal/storage"
	"google-ai-proxy/internal/workflow/websocket"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	// If APP_ENV is set (e.g. "dev"), load .env.{APP_ENV} first.
	var envPaths []string
	if appEnv := os.Getenv("APP_ENV"); appEnv != "" {
		envFile := ".env." + appEnv
		envPaths = append(envPaths,
			filepath.Join(".", envFile),
			filepath.Join("backend", envFile),
		)
	}
	envPaths = append(envPaths,
		filepath.Join(".", ".env"),
		filepath.Join("backend", ".env"),
		"/opt/nanobanana/.env",
		"/etc/google-ai-proxy/.env",
	)

	envLoaded := false
	for _, envPath := range envPaths {
		if err := godotenv.Load(envPath); err == nil {
			log.Printf("loaded .env: %s", envPath)
			envLoaded = true
			break
		}
	}
	if !envLoaded {
		log.Printf("warning: .env not found in standard locations, using process env")
		log.Printf("debug cwd: %s", getCurrentDir())
	}

	auth.InitSecretKey()
	db.InitDB()

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	email.InitRedis(redisAddr, os.Getenv("REDIS_PASSWORD"), 0)
	email.InitSMTPConfig()
	email.InitTemplates()

	if err := storage.InitOSS(); err != nil {
		log.Printf("warning: OSS init failed: %v", err)
	}

	// Initialize WebSocket hub for workflow
	wsHub := websocket.NewHub()
	go wsHub.Run()

	// Initialize workflow service
	api.InitWorkflow(wsHub)

	// Background workers.
	api.StartVideoTaskPoller()
	api.StartVerificationCleanup()
	api.StartGenerationCleanup()

	// Start model sync service
	api.StartModelSyncService()

	r := gin.Default()

	// Global error handler
	r.Use(api.ErrorHandler())

	// Health check endpoints
	r.GET("/health", api.GetHealth)
	r.GET("/health/live", api.GetHealthSimple)

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("/docs/swagger.json")))

	corsConfig := cors.DefaultConfig()
	corsOrigins := config.GetCORSOrigins()
	if corsOrigins != "" {
		corsConfig.AllowOrigins = strings.Split(corsOrigins, ",")
	} else {
		corsConfig.AllowOrigins = []string{"http://localhost:5173", "http://localhost:5174", "http://localhost:5175"}
	}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization", "X-Admin-Token", "Accept"}
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"}
	corsConfig.AllowCredentials = true
	r.Use(cors.New(corsConfig))

	// Serve local storage files (fallback when OSS is not configured).
	r.Static("/api/storage", "./storage")

	// Serve uploaded files from local storage
	r.Static("/uploads", "./uploads")

	// Serve Swagger documentation
	r.Static("/docs", "./docs")

	apiGroup := r.Group("/api")
	{
		// Public
		apiGroup.GET("/pricing", api.GetPricing)
		apiGroup.GET("/models", api.GetModels)

		// Auth
		apiGroup.POST("/auth/send-code", api.SendVerificationCode)
		apiGroup.POST("/auth/register", api.Register)
		apiGroup.POST("/auth/login", api.LoginWithEmail)
		apiGroup.POST("/auth/reset-password", api.ResetPassword)

		// Email verification
		apiGroup.POST("/email/send-verification", api.SendVerificationEmail)
		apiGroup.GET("/email/verify", api.VerifyEmail)
		apiGroup.POST("/email/resend-verification", api.ResendVerificationEmail)
		apiGroup.GET("/email/health", api.GetEmailServiceHealth)

		// OAuth
		apiGroup.GET("/auth/oauth/linuxdo", api.LinuxDoOAuthURL)
		apiGroup.POST("/auth/oauth/linuxdo/callback", api.LinuxDoOAuthCallback)

		// Payment callback (public, no auth required)
		apiGroup.GET("/payment/notify/linuxdo", api.LinuxDoCreditNotify)

		// User
		userGroup := apiGroup.Group("/user")
		userGroup.Use(api.UserAuthMiddleware())
		{
			userGroup.GET("/me", api.GetUserMe)
			userGroup.POST("/redeem", api.RedeemKey)
			userGroup.POST("/daily-checkin", api.DailyCheckin)
			userGroup.GET("/invitations", api.GetInvitationRecords)
			userGroup.GET("/credits/transactions", api.GetCreditTransactions)
			userGroup.GET("/notifications", api.ListUserNotifications)
			userGroup.POST("/notifications/read-all", api.MarkAllNotificationsRead)
			userGroup.POST("/notifications/:id/read", api.MarkNotificationRead)
			userGroup.POST("/bind-email", api.BindEmail)
			userGroup.POST("/upload/image", api.UploadImage)
			userGroup.POST("/upload/video", api.UploadVideo)

			// Payment (authenticated)
			userGroup.POST("/payment/create", api.CreatePaymentOrder)
			userGroup.GET("/payment/status/:orderNo", api.GetPaymentStatus)
			userGroup.GET("/payment/orders", api.GetPaymentOrders)
		}

		// Unified generation
		apiGroup.POST("/generate", api.UserAuthMiddleware(), api.UnifiedGenerate)
		apiGroup.POST("/prompt/optimize", api.UserAuthMiddleware(), api.OptimizePrompt)
		apiGroup.POST("/tools/reverse-prompt", api.UserAuthMiddleware(), api.ReversePrompt)

		// Public inspirations
		apiGroup.GET("/inspirations", api.ListPublicInspirations)
		apiGroup.GET("/inspirations/liked", api.UserAuthMiddleware(), api.ListLikedInspirations)
		apiGroup.GET("/inspirations/mine", api.UserAuthMiddleware(), api.ListMyInspirations)
		apiGroup.GET("/inspirations/:shareID", api.GetPublicInspiration)
		apiGroup.GET("/inspirations/:shareID/liked", api.UserAuthMiddleware(), api.GetInspirationLikeStatus)
		apiGroup.POST("/inspirations/:shareID/like", api.UserAuthMiddleware(), api.LikeInspiration)
		apiGroup.DELETE("/inspirations/:shareID/like", api.UserAuthMiddleware(), api.UnlikeInspiration)
		apiGroup.POST("/inspirations/:shareID/remix", api.UserAuthMiddleware(), api.MarkInspirationRemix)
		apiGroup.DELETE("/inspirations/:shareID", api.UserAuthMiddleware(), api.UnshareInspirationByShareID)
		apiGroup.POST("/inspirations/publish", api.UserAuthMiddleware(), api.PublishInspiration)
		apiGroup.GET("/inspiration-tags", api.ListInspirationTags)

		// Generation history
		generationsGroup := apiGroup.Group("/generations")
		generationsGroup.Use(api.UserAuthMiddleware())
		{
			generationsGroup.GET("", api.ListGenerations)
			generationsGroup.GET("/:id", api.GetGeneration)
			generationsGroup.PUT("/:id", api.UpdateGeneration)
			generationsGroup.POST("/:id/share", api.ShareGeneration)
			generationsGroup.DELETE("/:id/share", api.UnshareGeneration)
			generationsGroup.DELETE("/:id", api.DeleteGeneration)
		}

		// Workflow
		workflowGroup := apiGroup.Group("/workflow")
		workflowGroup.Use(api.UserAuthMiddleware())
		{
			workflowGroup.GET("/projects", api.GetWorkflowProjects)
			workflowGroup.POST("/projects", api.CreateWorkflowProject)
			workflowGroup.GET("/projects/:id", api.GetWorkflowProject)
			workflowGroup.DELETE("/projects/:id", api.DeleteWorkflowProject)
			workflowGroup.POST("/projects/:id/stage/:stage/process", api.ProcessWorkflowStage)
			workflowGroup.POST("/projects/:id/stage/:stage/confirm", api.ConfirmWorkflowStage)
			workflowGroup.PUT("/projects/:id/stage/:stage", api.EditWorkflowStage)
			workflowGroup.GET("/projects/:id/stage/:stage/status", api.GetWorkflowStageStatus)
			workflowGroup.GET("/projects/:id/assets", api.GetWorkflowAssets)
		}

		// WebSocket for workflow (separate group without JSON middleware)
		apiGroup.GET("/workflow/ws/:id", api.UserAuthMiddleware(), api.WorkflowWebSocket)

		// Model sync
		syncGroup := apiGroup.Group("/sync")
		{
			syncGroup.GET("/status", api.GetSyncStatus)
			syncGroup.GET("/config", api.GetSyncConfig)
			syncGroup.PUT("/config", api.SetSyncConfig)
			syncGroup.POST("/trigger", api.TriggerSync)
			syncGroup.POST("/execute", api.SyncModels)
			syncGroup.GET("/history", api.SyncHistory)
		}

		// Admin moderation
		// Admin login (public)
		apiGroup.POST("/admin/login", api.AdminLogin)
		adminGroup := apiGroup.Group("/admin")
		adminGroup.Use(adminapi.AuthMiddleware())
		{
			// Dashboard
			adminGroup.GET("/stats", adminapi.DashboardStats)
			// User management
			adminGroup.GET("/users", adminapi.ListUsers)
			adminGroup.GET("/users/:id", adminapi.GetUser)
			adminGroup.POST("/users/:id/ban", adminapi.BanUser)
			adminGroup.POST("/users/:id/unban", adminapi.UnbanUser)
			adminGroup.PUT("/users/:id/role", adminapi.SetRole)
			adminGroup.POST("/users/:id/reset-password", adminapi.ResetPassword)
			// Credits
			adminGroup.POST("/credits/grant", adminapi.GrantCredits)
			adminGroup.GET("/credits/transactions", adminapi.ListCreditTransactions)
			// Licenses
			adminGroup.GET("/licenses", adminapi.ListLicenses)
			adminGroup.POST("/licenses/generate", adminapi.GenerateLicenses)
			adminGroup.POST("/licenses/:id/disable", adminapi.DisableLicense)
			adminGroup.DELETE("/licenses/:id", adminapi.DeleteLicense)
			// Inspirations
			adminGroup.GET("/inspirations", adminapi.ListInspirations)
			adminGroup.POST("/inspirations/:id/review", adminapi.ReviewInspiration)
			// Payment orders
			adminGroup.GET("/payment/orders", adminapi.ListPaymentOrders)
			adminGroup.POST("/payment/orders/:id/refund", adminapi.RefundPaymentOrder)
			// Audit logs
			adminGroup.GET("/audit-logs", adminapi.ListAuditLogs)
		}
	}

	port := ":" + config.GetPort()
	log.Printf("server listening on %s", port)
	if err := r.Run(port); err != nil {
		log.Printf("server start failed: %v", err)
	}
}

func getCurrentDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return "unknown"
	}
	return dir
}
