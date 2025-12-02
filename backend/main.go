package main

import (
	"data-entry-app/db"
	"data-entry-app/handlers"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	// Initialize database
	database, err := db.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	// Create Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: handlers.ErrorHandler,
	})

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "http://localhost:5173", // Vite dev server
		AllowHeaders: "Origin, Content-Type, Accept",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))

	// API routes
	api := app.Group("/api")

	// Schema routes
	api.Get("/schemas", handlers.ListSchemas)
	api.Get("/schemas/:id", handlers.GetSchema)
	api.Post("/schemas", handlers.CreateSchema)
	api.Put("/schemas/:id", handlers.UpdateSchema)
	api.Delete("/schemas/:id", handlers.DeleteSchema)
	api.Get("/schemas/:id/objects", handlers.GetSchemaObjects)

	// Object routes
	api.Get("/objects", handlers.ListObjects)
	api.Get("/objects/:id", handlers.GetObject)
	api.Post("/objects", handlers.CreateObject)
	api.Put("/objects/:id", handlers.UpdateObject)
	api.Delete("/objects/:id", handlers.DeleteObject)
	api.Get("/objects/:id/references", handlers.GetObjectReferences)

	// Validation routes
	api.Post("/validate", handlers.ValidateObject)

	// Import/Export routes
	api.Get("/export", handlers.ExportDatabase)
	api.Post("/import", handlers.ImportDatabase)
	api.Get("/export/db", handlers.ExportDBFile)
	api.Post("/import/db", handlers.ImportDBFile)

	// Start server
	port := ":8080"
	log.Printf("Server starting on port %s", port)
	if err := app.Listen(port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
