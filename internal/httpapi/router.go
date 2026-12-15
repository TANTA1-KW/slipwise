package httpapi

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/filesystem"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"slipwise/internal/config"
)

// NewApp constructs the Fiber HTTP server with /api/v1/* routes and optional embedded static fallback.
func NewApp(cfg config.Config, staticFS embed.FS) (*fiber.App, error) {
	app := fiber.New(fiber.Config{
		AppName:   "SlipWise API",
		BodyLimit: 6 * 1024 * 1024, // 5 MB slip upload + multipart overhead (FR-SCAN-01)
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:3000,http://127.0.0.1:3000",
		AllowCredentials: true,
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowMethods:     "GET, POST, PUT, PATCH, DELETE, OPTIONS",
	}))

	v1 := app.Group("/api/v1")
	v1.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"app":    "slipwise",
			"stack":  "fiber",
		})
	})

	subFS, err := fs.Sub(staticFS, "static")
	if err != nil {
		return nil, err
	}
	app.Use("/", filesystem.New(filesystem.Config{
		Root: http.FS(subFS),
	}))

	return app, nil
}
