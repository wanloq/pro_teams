package models

import (
	"time"
)

// Job represents a job in the project management system.
type Job struct {
	ID              int       `json:"id"`
	ProjectID       int       `json:"project_id"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	Status          string    `json:"status"`
	BeforeMediaURL  string    `json:"before_media_url"`
	AfterMediaURL   string    `json:"after_media_url"`
	CreatedBy       int       `json:"created_by"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// NewJob creates a new Job instance.
func NewJob(projectID int, title, description string, createdBy int) *Job {
	return &Job{
		ProjectID:   projectID,
		Title:       title,
		Description: description,
		Status:      "Pending",
		CreatedBy:   createdBy,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

// UpdateStatus updates the job status.
func (j *Job) UpdateStatus(newStatus string) {
	j.Status = newStatus
	j.UpdatedAt = time.Now()
}

// SetMedia sets the media URLs for the job.
func (j *Job) SetMedia(beforeURL, afterURL string) {
	j.BeforeMediaURL = beforeURL
	j.AfterMediaURL = afterURL
	j.UpdatedAt = time.Now()
}