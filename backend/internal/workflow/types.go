package workflow

import (
	"encoding/json"
)

// Stage names
const (
	StageScript      = "script"
	StageStoryboard  = "storyboard"
	StageImages      = "images"
	StageVideos      = "videos"
	StageDubbing     = "dubbing"
	StageFinalClip   = "final_clip"
)

// Stage statuses
const (
	StatusPending    = "pending"
	StatusProcessing = "processing"
	StatusCompleted  = "completed"
	StatusConfirmed  = "confirmed"
	StatusFailed     = "failed"
)

// AllStages lists all workflow stages in order
var AllStages = []string{
	StageScript,
	StageStoryboard,
	StageImages,
	StageVideos,
	StageDubbing,
	StageFinalClip,
}

// ScriptResult represents the output of the script agent
type ScriptResult struct {
	Title       string   `json:"title"`
	Scenes      []Scene  `json:"scenes"`
	TotalDuration int    `json:"total_duration"`
}

// Scene represents a single scene in the script
type Scene struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
	Dialogue    string `json:"dialogue"`
	Duration    int    `json:"duration"` // in seconds
}

// StoryboardResult represents the output of the storyboard agent
type StoryboardResult struct {
	Shots []Shot `json:"shots"`
}

// Shot represents a single shot in the storyboard
type Shot struct {
	ShotID         int    `json:"shot_id"`
	SceneID        int    `json:"scene_id"`
	ImagePrompt    string `json:"image_prompt"`
	CameraMovement string `json:"camera_movement"`
	Duration       int    `json:"duration"`
	Dialogue       string `json:"dialogue"`
}

// ImagesResult represents the output of the image agent
type ImagesResult struct {
	Images []ImageItem `json:"images"`
}

// ImageItem represents a single generated image
type ImageItem struct {
	ShotID  int    `json:"shot_id"`
	URL     string `json:"url"`
	Prompt  string `json:"prompt"`
}

// VideosResult represents the output of the video agent
type VideosResult struct {
	Videos []VideoItem `json:"videos"`
}

// VideoItem represents a single generated video clip
type VideoItem struct {
	ShotID  int    `json:"shot_id"`
	URL     string `json:"url"`
	ImageURL string `json:"image_url"`
}

// DubbingResult represents the output of the dubbing agent
type DubbingResult struct {
	AudioURL string `json:"audio_url"`
	Subtitles string `json:"subtitles"` // SRT format
}

// FinalClipResult represents the output of the editing agent
type FinalClipResult struct {
	VideoURL string `json:"video_url"`
}

// ToJSON converts an object to JSON string
func ToJSON(v interface{}) string {
	data, _ := json.Marshal(v)
	return string(data)
}

// FromJSON parses JSON string to an object
func FromJSON(data string, v interface{}) error {
	return json.Unmarshal([]byte(data), v)
}
