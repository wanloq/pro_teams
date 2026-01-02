package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/wanloq/pro_teams/backend/handlers"
	"github.com/wanloq/pro_teams/backend/middleware"
	"github.com/wanloq/pro_teams/backend/storage"
)

func main() {
	app := fiber.New()

	// Middleware
	app.Use(middleware.ErrorHandler)
	app.Use(middleware.AuthMiddleware)

	// Database connection
	storage.ConnectDatabase()

	// Routes
	app.Post("/register", handlers.Register)
	app.Post("/login", handlers.Login)
	app.Post("/logout", handlers.Logout)

	app.Get("/projects", handlers.GetProjects)
	app.Post("/projects", handlers.CreateProject)
	app.Get("/projects/:id", handlers.GetProject)

	app.Get("/jobs", handlers.GetJobs)
	app.Post("/jobs", handlers.CreateJob)
	app.Put("/jobs/:id/status", handlers.UpdateJobStatus)
	app.Post("/jobs/:id/upload", handlers.UploadMedia)

	// Start the server
	app.Listen(":3000")
}
