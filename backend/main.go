package main

import (
	"context"
	"data-entry-app/db"
	"data-entry-app/handlers"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/filesystem"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/newrelic/go-agent/v3/newrelic"
)

func main() {
	if len(os.Args) > 1 {
		if err := runDatabaseCommand(context.Background(), os.Args[1:]); err != nil {
			log.Fatal(err)
		}
		return
	}

	// Initialize database
	database, err := db.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	// Initialize opt-in New Relic APM (no-op when NEW_RELIC_LICENSE_KEY is unset)
	nrApp, err := initNewRelic()
	if err != nil {
		log.Printf("New Relic APM disabled: %v", err)
	} else if nrApp != nil {
		defer nrApp.Shutdown(5 * time.Second)
	}

	// Start server
	addr := "127.0.0.1:8080"
	log.Printf("Server starting on %s", addr)
	if err := newApp(nrApp).Listen(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func runDatabaseCommand(ctx context.Context, args []string) error {
	if len(args) != 2 || args[1] == "" || (args[0] != "backup" && args[0] != "restore") {
		return errors.New("usage: data-entry-app backup <dest> | data-entry-app restore <src> (stop the server first)")
	}
	path, err := db.DatabasePath()
	if err != nil {
		return err
	}
	if args[0] == "backup" {
		return db.Backup(ctx, path, args[1])
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("failed to create data directory: %w", err)
	}
	return db.Restore(ctx, args[1], path)
}

//go:embed all:dist
var frontendFS embed.FS

// devOrigin is the Vite dev server, allowed to call the API cross-origin.
const devOrigin = "http://localhost:5173"

// localOnly blocks cross-site requests (CSRF via simple form/multipart POSTs, which
// CORS does not stop) and DNS-rebinding requests whose Host is not loopback.
func localOnly(c *fiber.Ctx) error {
	requestHost := string(c.Request().Host())
	host := requestHost
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if host != "localhost" && host != "127.0.0.1" {
		return fiber.NewError(fiber.StatusForbidden, "Forbidden host")
	}
	if origin := c.Get(fiber.HeaderOrigin); origin != "" && origin != devOrigin && origin != "http://"+requestHost {
		return fiber.NewError(fiber.StatusForbidden, "Forbidden origin")
	}
	return c.Next()
}

func newApp(nrApps ...*newrelic.Application) *fiber.App {
	// Create Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: handlers.ErrorHandler,
	})

	// Middleware
	app.Use(recover.New())
	if len(nrApps) > 0 && nrApps[0] != nil {
		app.Use(newRelicMiddleware(nrApps[0]))
	}
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: devOrigin,
		AllowHeaders: "Origin, Content-Type, Accept",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))
	app.Use(localOnly)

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

	if _, err := fs.Stat(frontendFS, "dist/frontend/index.html"); err == nil {
		frontend, err := fs.Sub(frontendFS, "dist/frontend")
		if err != nil {
			panic(err)
		}
		root := http.FS(frontend)
		isAPIPath := func(c *fiber.Ctx) bool {
			path := strings.ToLower(c.Path())
			return path == "/api" || strings.HasPrefix(path, "/api/")
		}
		app.Use("/", filesystem.New(filesystem.Config{
			Root: root,
			Next: isAPIPath,
		}))
		app.Use(func(c *fiber.Ctx) error {
			if (c.Method() != fiber.MethodGet && c.Method() != fiber.MethodHead) ||
				isAPIPath(c) || strings.HasPrefix(strings.ToLower(c.Path()), "/assets/") {
				return c.Next()
			}
			return filesystem.SendFile(c, root, "/index.html")
		})
	}

	return app
}
