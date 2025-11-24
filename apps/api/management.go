package main

import (
	"encoding/json"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// MockRoute represents a mock endpoint
type MockRoute struct {
	URL      string `json:"url"`
	FilePath string `json:"file_path"`
	App      string `json:"app,omitempty"`
	Module   string `json:"module,omitempty"`
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
}

// ListMocksResponse contains all registered mocks
type ListMocksResponse struct {
	Total   int                 `json:"total"`
	Mocks   []MockRoute         `json:"mocks"`
	Apps    []string            `json:"apps"`
	Modules map[string][]string `json:"modules"` // app -> modules
}

// setupRouteManagementEndpoints adds endpoints for managing routes
func setupRouteManagementEndpoints(app *fiber.App, mocksDir string) {
	// List all mocks
	app.Get("/api/mocks", func(c *fiber.Ctx) error {
		log.Printf("[API] Listing all mocks")

		response := ListMocksResponse{
			Mocks:   []MockRoute{},
			Apps:    []string{},
			Modules: make(map[string][]string),
		}

		appSet := make(map[string]bool)
		moduleSet := make(map[string]map[string]bool)

		// Walk through mocks directory
		err := filepath.WalkDir(mocksDir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			// Skip directories and non-JSON files
			if d.IsDir() || !strings.HasSuffix(d.Name(), ".json") {
				return nil
			}

			// Get file info
			info, err := d.Info()
			if err != nil {
				return err
			}

			// Get relative path from mocks directory
			relPath, err := filepath.Rel(mocksDir, path)
			if err != nil {
				return err
			}

			// Parse path segments
			segments := strings.Split(filepath.ToSlash(relPath), "/")
			var app, module, filename string

			switch len(segments) {
			case 1:
				// mocks/file.json
				filename = segments[0]
			case 2:
				// mocks/app/file.json
				app = segments[0]
				filename = segments[1]
			case 3:
				// mocks/app/module/file.json
				app = segments[0]
				module = segments[1]
				filename = segments[2]
			default:
				// Deeper nesting - take last segment as filename
				app = segments[0]
				module = segments[len(segments)-2]
				filename = segments[len(segments)-1]
			}

			// Track apps and modules
			if app != "" {
				appSet[app] = true
				if moduleSet[app] == nil {
					moduleSet[app] = make(map[string]bool)
				}
				if module != "" {
					moduleSet[app][module] = true
				}
			}

			// Build URL
			url := buildMockURL(app, module, filename)

			// Add to response
			response.Mocks = append(response.Mocks, MockRoute{
				URL:      url,
				FilePath: relPath,
				App:      app,
				Module:   module,
				Filename: filename,
				Size:     info.Size(),
			})

			return nil
		})

		if err != nil {
			log.Printf("[API] Error listing mocks: %v", err)
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to list mocks")
		}

		// Convert sets to slices
		for app := range appSet {
			response.Apps = append(response.Apps, app)
		}
		for app, modules := range moduleSet {
			response.Modules[app] = []string{}
			for module := range modules {
				response.Modules[app] = append(response.Modules[app], module)
			}
		}

		response.Total = len(response.Mocks)

		log.Printf("[API] Found %d mocks across %d apps", response.Total, len(response.Apps))
		return c.JSON(response)
	})

	// Delete a mock
	app.Delete("/api/mocks", func(c *fiber.Ctx) error {
		app := c.Query("app")
		module := c.Query("module")
		filename := c.Query("filename")

		if filename == "" {
			return fiber.NewError(fiber.StatusBadRequest, "filename query parameter is required")
		}

		log.Printf("[API] Delete request - App: %s, Module: %s, Filename: %s", app, module, filename)

		// Build file path
		filePath, err := buildMockPath(mocksDir, app, module, filename)
		if err != nil {
			log.Printf("[API] Invalid path: %v", err)
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}

		// Check if file exists
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			return fiber.NewError(fiber.StatusNotFound, "Mock file not found")
		}

		// Delete file
		if err := os.Remove(filePath); err != nil {
			log.Printf("[API] Failed to delete file %s: %v", filePath, err)
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to delete mock")
		}

		log.Printf("[API] Successfully deleted: %s", filePath)

		return c.JSON(fiber.Map{
			"message": "Mock deleted successfully",
			"file":    filePath,
		})
	})

	// Get mock content
	app.Get("/api/mocks/content", func(c *fiber.Ctx) error {
		app := c.Query("app")
		module := c.Query("module")
		filename := c.Query("filename")

		if filename == "" {
			return fiber.NewError(fiber.StatusBadRequest, "filename query parameter is required")
		}

		// Build file path
		filePath, err := buildMockPath(mocksDir, app, module, filename)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}

		// Read file
		data, err := os.ReadFile(filePath)
		if err != nil {
			if os.IsNotExist(err) {
				return fiber.NewError(fiber.StatusNotFound, "Mock file not found")
			}
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to read mock")
		}

		// Parse and return JSON
		var jsonData interface{}
		if err := json.Unmarshal(data, &jsonData); err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "Invalid JSON in mock file")
		}

		return c.JSON(jsonData)
	})
}
