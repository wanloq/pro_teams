package services

import (
	"context"
	"errors"
	"time"

	"github.com/wanloq/pro_teams/backend/models"
	"github.com/wanloq/pro_teams/backend/storage"
)

type JobService struct {
	db *storage.Database
}

func NewJobService(db *storage.Database) *JobService {
	return &JobService{db: db}
}

func (s *JobService) CreateJob(ctx context.Context, job *models.Job) error {
	job.CreatedAt = time.Now()
	job.Status = "Pending"
	return s.db.CreateJob(ctx, job)
}

func (s *JobService) UpdateJobStatus(ctx context.Context, jobID int, status string) error {
	validStatuses := []string{"Pending", "In Progress", "Completed", "Under Review", "Payment Ready"}
	if !contains(validStatuses, status) {
		return errors.New("invalid job status")
	}
	return s.db.UpdateJobStatus(ctx, jobID, status)
}

func (s *JobService) UploadMedia(ctx context.Context, jobID int, beforeMediaURL, afterMediaURL string) error {
	job, err := s.db.GetJobByID(ctx, jobID)
	if err != nil {
		return err
	}

	if beforeMediaURL != "" {
		job.BeforeMediaURL = beforeMediaURL
		if job.Status == "Pending" {
			job.Status = "In Progress"
		}
	}

	if afterMediaURL != "" {
		job.AfterMediaURL = afterMediaURL
		if job.Status == "In Progress" {
			job.Status = "Completed"
		}
	}

	return s.db.UpdateJob(ctx, job)
}

func contains(slice []string, item string) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}
