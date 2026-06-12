package workflow

import (
	"errors"
	"fmt"
	"log"
	"time"

	"google-ai-proxy/internal/db"
	"google-ai-proxy/internal/workflow/agents"
	"google-ai-proxy/internal/workflow/websocket"
	"gorm.io/gorm"
)

// Service manages workflow operations
type Service struct {
	db     *gorm.DB
	wsHub  *websocket.Hub
}

// NewService creates a new workflow service
func NewService(wsHub *websocket.Hub) *Service {
	return &Service{
		db:    db.DB,
		wsHub: wsHub,
	}
}

// CreateProject creates a new workflow project
func (s *Service) CreateProject(userID uint64, title string, idea string, config string) (*db.WorkflowProject, error) {
	project := &db.WorkflowProject{
		UserID: userID,
		Title:  title,
		Idea:   idea,
		Status: "draft",
		Config: config,
	}
	
	if err := s.db.Create(project).Error; err != nil {
		return nil, err
	}
	
	// Initialize all stages
	for i, stage := range AllStages {
		workflowStage := &db.WorkflowStage{
			ProjectID: project.ID,
			Stage:     stage,
			Status:    StatusPending,
		}
		// First stage is enabled
		if i == 0 {
			workflowStage.Status = StatusPending
		}
		if err := s.db.Create(workflowStage).Error; err != nil {
			return nil, err
		}
	}
	
	log.Printf("[Workflow] Created project %d for user %d", project.ID, userID)
	return project, nil
}

// GetProject gets a project by ID
func (s *Service) GetProject(projectID uint64, userID uint64) (*db.WorkflowProject, error) {
	var project db.WorkflowProject
	if err := s.db.Where("id = ? AND user_id = ?", projectID, userID).First(&project).Error; err != nil {
		return nil, err
	}
	return &project, nil
}

// ListProjects lists all projects for a user
func (s *Service) ListProjects(userID uint64) ([]db.WorkflowProject, error) {
	var projects []db.WorkflowProject
	if err := s.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&projects).Error; err != nil {
		return nil, err
	}
	return projects, nil
}

// DeleteProject deletes a project
func (s *Service) DeleteProject(projectID uint64, userID uint64) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("project_id = ?", projectID).Delete(&db.WorkflowStage{}).Error; err != nil {
			return err
		}
		if err := tx.Where("project_id = ?", projectID).Delete(&db.WorkflowMediaAsset{}).Error; err != nil {
			return err
		}
		if err := tx.Where("id = ? AND user_id = ?", projectID, userID).Delete(&db.WorkflowProject{}).Error; err != nil {
			return err
		}
		return nil
	})
}

// GetProjectWithStages gets a project with all its stages
func (s *Service) GetProjectWithStages(projectID uint64, userID uint64) (*db.WorkflowProject, []db.WorkflowStage, error) {
	project, err := s.GetProject(projectID, userID)
	if err != nil {
		return nil, nil, err
	}
	
	var stages []db.WorkflowStage
	if err := s.db.Where("project_id = ?", projectID).Order("created_at ASC").Find(&stages).Error; err != nil {
		return nil, nil, err
	}
	
	return project, stages, nil
}

// GetStage gets a specific stage
func (s *Service) GetStage(projectID uint64, stage string) (*db.WorkflowStage, error) {
	var workflowStage db.WorkflowStage
	if err := s.db.Where("project_id = ? AND stage = ?", projectID, stage).First(&workflowStage).Error; err != nil {
		return nil, err
	}
	return &workflowStage, nil
}

// UpdateStage updates a stage
func (s *Service) UpdateStage(stage *db.WorkflowStage) error {
	return s.db.Save(stage).Error
}

// ProcessStage starts processing a stage
func (s *Service) ProcessStage(projectID uint64, stage string, userID uint64) error {
	workflowStage, err := s.GetStage(projectID, stage)
	if err != nil {
		return err
	}
	
	if workflowStage.Status != StatusPending && workflowStage.Status != StatusFailed {
		return fmt.Errorf("stage is not in pending or failed state")
	}
	
	// Update stage to processing
	workflowStage.Status = StatusProcessing
	workflowStage.Progress = 0
	if err := s.UpdateStage(workflowStage); err != nil {
		return err
	}
	
	// Broadcast status update
	s.wsHub.BroadcastStageStatus(projectID, stage, StatusProcessing, 0, "Starting processing...")
	
	// Get input from previous stage
	input, err := s.getStageInput(projectID, stage)
	if err != nil {
		return s.failStage(workflowStage, err.Error())
	}
	
	// Start async processing
	go s.processStageAsync(projectID, stage, input)
	
	return nil
}

// getStageInput gets the input for a stage from the previous stage
func (s *Service) getStageInput(projectID uint64, stage string) (interface{}, error) {
	if stage == StageScript {
		// First stage uses the project idea
		var project db.WorkflowProject
		if err := s.db.First(&project, projectID).Error; err != nil {
			return nil, err
		}
		return project.Idea, nil
	}
	
	// Find previous stage
	prevStage := ""
	for i, s := range AllStages {
		if s == stage && i > 0 {
			prevStage = AllStages[i-1]
			break
		}
	}
	
	if prevStage == "" {
		return nil, fmt.Errorf("no previous stage found")
	}
	
	prevWorkflowStage, err := s.GetStage(projectID, prevStage)
	if err != nil {
		return nil, err
	}
	
	if prevWorkflowStage.Status != StatusConfirmed {
		return nil, fmt.Errorf("previous stage is not confirmed")
	}
	
	return prevWorkflowStage.ResultData, nil
}

// processStageAsync processes a stage asynchronously
func (s *Service) processStageAsync(projectID uint64, stage string, input interface{}) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[Workflow] Panic processing stage %s: %v", stage, r)
			s.failStageByID(projectID, stage, "Internal error")
		}
	}()
	
	log.Printf("[Workflow] Processing stage %s for project %d", stage, projectID)
	
	// Get agent
	agent, err := agents.GetAgent(stage)
	if err != nil {
		s.failStageByID(projectID, stage, err.Error())
		return
	}
	
	// Simulate progress
	for i := 20; i <= 80; i += 20 {
		time.Sleep(500 * time.Millisecond)
		s.updateStageProgress(projectID, stage, i, fmt.Sprintf("Processing... %d%%", i))
	}
	
	// Execute agent
	result, err := agent.Execute(input, nil)
	if err != nil {
		s.failStageByID(projectID, stage, err.Error())
		return
	}
	
	// Update stage with result
	workflowStage, err := s.GetStage(projectID, stage)
	if err != nil {
		log.Printf("[Workflow] Error getting stage: %v", err)
		return
	}
	
	workflowStage.Status = StatusCompleted
	workflowStage.Progress = 100
	workflowStage.ResultData = ToJSON(result)
	
	if err := s.UpdateStage(workflowStage); err != nil {
		log.Printf("[Workflow] Error updating stage: %v", err)
		return
	}
	
	s.wsHub.BroadcastStageStatus(projectID, stage, StatusCompleted, 100, "Completed!")
	log.Printf("[Workflow] Stage %s completed for project %d", stage, projectID)
}

// updateStageProgress updates stage progress
func (s *Service) updateStageProgress(projectID uint64, stage string, progress int, message string) {
	workflowStage, err := s.GetStage(projectID, stage)
	if err != nil {
		return
	}
	workflowStage.Progress = progress
	s.UpdateStage(workflowStage)
	s.wsHub.BroadcastStageStatus(projectID, stage, StatusProcessing, progress, message)
}

// failStage marks a stage as failed
func (s *Service) failStage(workflowStage *db.WorkflowStage, errorMessage string) error {
	workflowStage.Status = StatusFailed
	workflowStage.ErrorMessage = errorMessage
	workflowStage.RetryCount++
	if err := s.UpdateStage(workflowStage); err != nil {
		return err
	}
	s.wsHub.BroadcastStageStatus(workflowStage.ProjectID, workflowStage.Stage, StatusFailed, 0, errorMessage)
	return errors.New(errorMessage)
}

// failStageByID fails a stage by ID
func (s *Service) failStageByID(projectID uint64, stage string, errorMessage string) {
	workflowStage, err := s.GetStage(projectID, stage)
	if err != nil {
		log.Printf("[Workflow] Error getting stage: %v", err)
		return
	}
	s.failStage(workflowStage, errorMessage)
}

// ConfirmStage confirms a stage and enables the next one
func (s *Service) ConfirmStage(projectID uint64, stage string, userID uint64) error {
	workflowStage, err := s.GetStage(projectID, stage)
	if err != nil {
		return err
	}
	
	if workflowStage.Status != StatusCompleted {
		return fmt.Errorf("stage is not completed")
	}
	
	// Update current stage
	workflowStage.Status = StatusConfirmed
	if err := s.UpdateStage(workflowStage); err != nil {
		return err
	}
	
	s.wsHub.BroadcastStageStatus(projectID, stage, StatusConfirmed, 100, "Confirmed!")
	
	// Enable next stage
	nextStage := ""
	for i, s := range AllStages {
		if s == stage && i < len(AllStages)-1 {
			nextStage = AllStages[i+1]
			break
		}
	}
	
	if nextStage != "" {
		nextWorkflowStage, err := s.GetStage(projectID, nextStage)
		if err == nil {
			nextWorkflowStage.Status = StatusPending
			nextWorkflowStage.InputData = workflowStage.ResultData
			s.UpdateStage(nextWorkflowStage)
			s.wsHub.BroadcastStageStatus(projectID, nextStage, StatusPending, 0, "Ready!")
		}
	}
	
	return nil
}

// EditStage edits a stage's result data
func (s *Service) EditStage(projectID uint64, stage string, resultData string, userID uint64) error {
	workflowStage, err := s.GetStage(projectID, stage)
	if err != nil {
		return err
	}
	
	workflowStage.ResultData = resultData
	if workflowStage.Status == StatusPending {
		workflowStage.Status = StatusCompleted
	}
	return s.UpdateStage(workflowStage)
}

// GetAssets gets media assets for a project
func (s *Service) GetAssets(projectID uint64, stage string) ([]db.WorkflowMediaAsset, error) {
	var assets []db.WorkflowMediaAsset
	query := s.db.Where("project_id = ?", projectID)
	if stage != "" {
		query = query.Where("stage = ?", stage)
	}
	if err := query.Order("created_at DESC").Find(&assets).Error; err != nil {
		return nil, err
	}
	return assets, nil
}
