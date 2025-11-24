package main

import (
	"encoding/json"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

// setupDynamicMockRoutes creates routes for all mock files with their configurations
func setupDynamicMockRoutes(app *fiber.App, mocksDir string) error {
	log.Printf("[Dynamic Routes] Scanning for mock endpoints in: %s", mocksDir)

	routeCount := 0

	// Walk through mocks directory
	err := filepath.WalkDir(mocksDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip directories and non-JSON files
		if d.IsDir() {
			return nil
		}

		// Skip config files
		if strings.HasSuffix(d.Name(), ".config.json") {
			return nil
		}

		// Only process .json data files
		if !strings.HasSuffix(d.Name(), ".json") {
			return nil
		}

		// Load configuration
		config, err := LoadMockConfig(GetConfigPath(path))
		if err != nil {
			log.Printf("[Dynamic Routes] Warning: Failed to load config for %s: %v", path, err)
			config = DefaultMockConfig()
		}

		// Get relative path from mocks directory
		relPath, err := filepath.Rel(mocksDir, path)
		if err != nil {
			log.Printf("[Dynamic Routes] Warning: Failed to get relative path for %s: %v", path, err)
			return nil
		}

		// Build URL path without .json extension for cleaner URLs
		urlPath := "/mocks/" + filepath.ToSlash(relPath)
		urlPathWithoutExt := strings.TrimSuffix(urlPath, ".json")

		// Register route based on HTTP method (without .json extension)
		switch strings.ToUpper(config.Method) {
		case "GET":
			app.Get(urlPathWithoutExt, createMockHandler(path, config))
			// Also support with .json extension for backward compatibility
			app.Get(urlPath, createMockHandler(path, config))
		case "POST":
			app.Post(urlPathWithoutExt, createMockHandler(path, config))
			app.Post(urlPath, createMockHandler(path, config))
		case "PUT":
			app.Put(urlPathWithoutExt, createMockHandler(path, config))
			app.Put(urlPath, createMockHandler(path, config))
		case "PATCH":
			app.Patch(urlPathWithoutExt, createMockHandler(path, config))
			app.Patch(urlPath, createMockHandler(path, config))
		case "DELETE":
			app.Delete(urlPathWithoutExt, createMockHandler(path, config))
			app.Delete(urlPath, createMockHandler(path, config))
		case "OPTIONS":
			app.Options(urlPathWithoutExt, createMockHandler(path, config))
			app.Options(urlPath, createMockHandler(path, config))
		case "HEAD":
			app.Head(urlPathWithoutExt, createMockHandler(path, config))
			app.Head(urlPath, createMockHandler(path, config))
		default:
			// Default to GET if method is invalid
			log.Printf("[Dynamic Routes] Warning: Invalid method '%s' for %s, defaulting to GET", config.Method, urlPathWithoutExt)
			app.Get(urlPathWithoutExt, createMockHandler(path, config))
			app.Get(urlPath, createMockHandler(path, config))
		}

		routeCount++
		log.Printf("[Dynamic Routes] Registered: %s %s (Status: %d, Delay: %dms)",
			config.Method, urlPathWithoutExt, config.StatusCode, config.DelayMs)

		return nil
	})

	if err != nil {
		return err
	}

	log.Printf("[Dynamic Routes] Successfully registered %d mock endpoints", routeCount)
	return nil
}

// createMockHandler creates a handler function for a mock endpoint
func createMockHandler(dataPath string, config MockConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Apply delay if configured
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
	}
}

// reloadDynamicRoutes reloads all dynamic mock routes
// Note: This is a simplified approach. In production, you might want to
// use a more sophisticated routing mechanism that can update without restart
func reloadDynamicRoutes(app *fiber.App, mocksDir string) error {
	log.Printf("[Dynamic Routes] Reloading mock endpoints...")
	// In Fiber v2, we can't easily remove routes, so this would typically
	// require a server restart. For now, we'll just log a warning.
	log.Printf("[Dynamic Routes] Note: Dynamic route reloading requires server restart")
	return setupDynamicMockRoutes(app, mocksDir)
}
