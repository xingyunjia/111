package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"google-ai-proxy/internal/auth"
	"google-ai-proxy/internal/workflow"
	"google-ai-proxy/internal/workflow/websocket"
)

var (
	workflowService *workflow.Service
	wsHub          *websocket.Hub
)

// InitWorkflow initializes the workflow service
func InitWorkflow(hub *websocket.Hub) {
	wsHub = hub
	workflowService = workflow.NewService(hub)
}

// GetWorkflowProjects returns all workflow projects for the user
func GetWorkflowProjects(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	projects, err := workflowService.ListProjects(userID.(uint64))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"projects": projects})
}

// CreateWorkflowProject creates a new workflow project
func CreateWorkflowProject(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req struct {
		Title  string `json:"title" binding:"required"`
		Idea   string `json:"idea" binding:"required"`
		Config string `json:"config"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	project, err := workflowService.CreateProject(userID.(uint64), req.Title, req.Idea, req.Config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"project": project})
}

// GetWorkflowProject returns a workflow project with stages
func GetWorkflowProject(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	projectID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	project, stages, err := workflowService.GetProjectWithStages(projectID, userID.(uint64))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"project": project,
		"stages":  stages,
	})
}

// DeleteWorkflowProject deletes a workflow project
func DeleteWorkflowProject(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	projectID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	if err := workflowService.DeleteProject(projectID, userID.(uint64)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Project deleted"})
}

// ProcessWorkflowStage processes a workflow stage
func ProcessWorkflowStage(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	projectID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	stage := c.Param("stage")
	if stage == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Stage is required"})
		return
	}

	if err := workflowService.ProcessStage(projectID, stage, userID.(uint64)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Processing started"})
}

// ConfirmWorkflowStage confirms a workflow stage
func ConfirmWorkflowStage(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	projectID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	stage := c.Param("stage")
	if stage == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Stage is required"})
		return
	}

	if err := workflowService.ConfirmStage(projectID, stage, userID.(uint64)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Stage confirmed"})
}

// EditWorkflowStage edits a workflow stage
func EditWorkflowStage(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	projectID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	stage := c.Param("stage")
	if stage == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Stage is required"})
		return
	}

	var req struct {
		ResultData string `json:"result_data" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := workflowService.EditStage(projectID, stage, req.ResultData, userID.(uint64)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Stage updated"})
}

// GetWorkflowStageStatus gets a stage's status
func GetWorkflowStageStatus(c *gin.Context) {
	_, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	projectID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	stage := c.Param("stage")
	if stage == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Stage is required"})
		return
	}

	workflowStage, err := workflowService.GetStage(projectID, stage)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Stage not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stage": workflowStage})
}

// GetWorkflowAssets gets media assets for a project
func GetWorkflowAssets(c *gin.Context) {
	_, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	projectID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	stage := c.Query("stage")

	assets, err := workflowService.GetAssets(projectID, stage)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"assets": assets})
}

// WorkflowWebSocket handles WebSocket connections for workflow
func WorkflowWebSocket(c *gin.Context) {
	// Try to get user_id from context first (middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		// Fallback: try to get token from query param
		token := c.Query("token")
		if token != "" {
			// Parse token manually
			claims, err := auth.ValidateUserToken(token)
			if err == nil {
				userID = claims.UserID
				exists = true
			}
		}
	}

	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	projectID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	websocket.ServeWs(wsHub, c.Writer, c.Request, projectID, userID.(uint64))
}
