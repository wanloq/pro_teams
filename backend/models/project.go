package models

import (
	"time"
)

// Project represents a project in the system.
type Project struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedBy   int       `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
}

// NewProject creates a new project instance.
func NewProject(name string, description string, createdBy int) *Project {
	return &Project{
		Name:        name,
		Description: description,
		CreatedBy:   createdBy,
		CreatedAt:   time.Now(),
	}
}