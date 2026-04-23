package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

// setupDynamicMockRoutes creates a catch-all route for all mock files
func setupDynamicMockRoutes(app *fiber.App, mocksDir string) error {
	log.Printf("[Dynamic Routes] Setting up dynamic catch-all route for mocks in: %s", mocksDir)

	// Use a catch-all route to handle all requests starting with /mocks/
	// This allows new mocks to be accessible immediately without server restart.
	app.All("/mocks/*", func(c *fiber.Ctx) error {
		path := c.Params("*")
		if path == "" {
			return fiber.NewError(fiber.StatusNotFound, "Mock path not specified")
		}

		// Try to find the mock file
		// We support both /mocks/app/module/data and /mocks/app/module/data.json
		dataPath := filepath.Join(mocksDir, path)
		if !strings.HasSuffix(dataPath, ".json") {
			dataPath += ".json"
		}

		// Check if file exists
		if _, err := os.Stat(dataPath); os.IsNotExist(err) {
			log.Printf("[Dynamic Routes] Mock not found: %s", dataPath)
			return fiber.NewError(fiber.StatusNotFound, "Mock not found")
		}

		// Load configuration
		config, err := LoadMockConfig(GetConfigPath(dataPath))
		if err != nil {
			log.Printf("[Dynamic Routes] Warning: Failed to load config for %s: %v", dataPath, err)
			config = DefaultMockConfig()
		}

		// Validate HTTP method
		// Allow OPTIONS for CORS preflight
		if c.Method() != "OPTIONS" && strings.ToUpper(c.Method()) != strings.ToUpper(config.Method) {
			log.Printf("[Dynamic Routes] Method not allowed: %s (expected %s) for %s", c.Method(), config.Method, path)
			return fiber.NewError(fiber.StatusMethodNotAllowed, "Method not allowed")
		}

		// Apply configured delay
		if config.DelayMs > 0 {
			time.Sleep(time.Duration(config.DelayMs) * time.Millisecond)
		}

		// Set custom headers
		for key, value := range config.Headers {
			c.Set(key, value)
		}

		// Ensure Content-Type is set
		if c.Get("Content-Type") == "" {
			c.Set("Content-Type", "application/json")
		}

		// Read and return the JSON file
		data, err := os.ReadFile(dataPath)
		if err != nil {
			log.Printf("[Mock Handler] Error reading file %s: %v", dataPath, err)
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to read mock data")
		}

		// Parse JSON to validate it
		var jsonData interface{}
		if err := json.Unmarshal(data, &jsonData); err != nil {
			log.Printf("[Mock Handler] Invalid JSON in file %s: %v", dataPath, err)
			return fiber.NewError(fiber.StatusInternalServerError, "Invalid JSON data")
		}

		// Return with configured status code
		return c.Status(config.StatusCode).JSON(jsonData)
	})

	log.Printf("[Dynamic Routes] Dynamic catch-all route registered")
	return nil
}

// reloadDynamicRoutes is now a no-op as routing is dynamic
func reloadDynamicRoutes(app *fiber.App, mocksDir string) error {
	log.Printf("[Dynamic Routes] Routing is already dynamic, no reload needed")
	return nil
}
