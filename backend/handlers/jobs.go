package handlers

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/wanloq/pro_teams/backend/models"
	"github.com/wanloq/pro_teams/backend/services"
)

// JobHandler struct to hold job service
type JobHandler struct {
	JobService services.JobService
}

// CreateJob handles the creation of a new job
func (h *JobHandler) CreateJob(c *fiber.Ctx) error {
	var job models.Job
	if err := c.BodyParser(&job); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	createdJob, err := h.JobService.CreateJob(&job)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Could not create job"})
	}

	return c.Status(http.StatusCreated).JSON(createdJob)
}

// UpdateJobStatus handles updating the status of a job
func (h *JobHandler) UpdateJobStatus(c *fiber.Ctx) error {
	jobID := c.Params("id")
	var statusUpdate struct {
		Status string `json:"status"`
	}

	if err := c.BodyParser(&statusUpdate); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	updatedJob, err := h.JobService.UpdateJobStatus(jobID, statusUpdate.Status)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Could not update job status"})
	}

	return c.JSON(updatedJob)
}

// UploadMedia handles media uploads for a job
func (h *JobHandler) UploadMedia(c *fiber.Ctx) error {
	jobID := c.Params("id")
	// Logic for handling file uploads goes here
	// This will involve saving the file and updating the job record

	return c.SendStatus(http.StatusOK)
}

// GetJobs retrieves all jobs for a project
func (h *JobHandler) GetJobs(c *fiber.Ctx) error {
	projectID := c.Params("project_id")
	jobs, err := h.JobService.GetJobsByProjectID(projectID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Could not retrieve jobs"})
	}

	return c.JSON(jobs)
}
