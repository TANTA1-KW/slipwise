package cmd

import (
	"embed"
	"fmt"
	"log"

	"slipwise/internal/config"
	"slipwise/internal/httpapi"
)

// Execute parses CLI arguments and starts the Fiber HTTP server.
func Execute(args []string, staticFS embed.FS) error {
	cfg := config.Load()

	app, err := httpapi.NewApp(cfg, staticFS)
	if err != nil {
		return fmt.Errorf("failed to initialize Fiber app: %w", err)
	}

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("Slipwise Fiber server listening on %s", addr)
	return app.Listen(addr)
}
