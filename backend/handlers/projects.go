package handlers

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/wanloq/pro_teams/backend/models"
	"github.com/wanloq/pro_teams/backend/services"
)

// CreateProject handles the creation of a new project
func CreateProject(c *fiber.Ctx) error {
	var project models.Project
	if err := c.BodyParser(&project); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	createdProject, err := services.CreateProject(&project)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Could not create project"})
	}

	return c.Status(http.StatusCreated).JSON(createdProject)
}

// GetProjects retrieves all projects for the authenticated user
func GetProjects(c *fiber.Ctx) error {
	projects, err := services.GetProjects()
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Could not retrieve projects"})
	}

	return c.JSON(projects)
}

// GetProject retrieves a specific project by ID
func GetProject(c *fiber.Ctx) error {
	id := c.Params("id")
	project, err := services.GetProjectByID(id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Project not found"})
	}

	return c.JSON(project)
}

// UpdateProject handles updating project details
func UpdateProject(c *fiber.Ctx) error {
	id := c.Params("id")
	var project models.Project
	if err := c.BodyParser(&project); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	updatedProject, err := services.UpdateProject(id, &project)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Could not update project"})
	}

	return c.JSON(updatedProject)
}

// DeleteProject handles the deletion of a project
func DeleteProject(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := services.DeleteProject(id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Could not delete project"})
	}

	return c.SendStatus(http.StatusNoContent)
}
