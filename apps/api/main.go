package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
)

type GenerateRequest struct {
	Prompt      string            `json:"prompt"`
	Filename    string            `json:"filename"`
	App         string            `json:"app"`         // Optional: app/team name
	Module      string            `json:"module"`      // Optional: module/feature name
	Method      string            `json:"method"`      // Optional: HTTP method (default: GET)
	StatusCode  int               `json:"status_code"` // Optional: HTTP status code (default: 200)
	Headers     map[string]string `json:"headers"`     // Optional: Custom response headers
	DelayMs     int               `json:"delay_ms"`    // Optional: Response delay in ms
	Description string            `json:"description"` // Optional: Endpoint description
}

type GenerateResponse struct {
	URL         string            `json:"url"`
	Data        json.RawMessage   `json:"data"`
	App         string            `json:"app,omitempty"`
	Module      string            `json:"module,omitempty"`
	Method      string            `json:"method"`
	StatusCode  int               `json:"status_code"`
	Headers     map[string]string `json:"headers,omitempty"`
	DelayMs     int               `json:"delay_ms"`
	Description string            `json:"description,omitempty"`
}

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Get API configuration
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Fatal("OPENAI_API_KEY environment variable is required")
	}

	// Get API base URL (allows using OpenRouter or other providers)
	baseURL := os.Getenv("OPENAI_BASE_URL")
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1" // Default to OpenAI
	}

	// Get model name (defaults to GPT-3.5 Turbo)
	model := os.Getenv("OPENAI_MODEL")
	if model == "" {
		model = "gpt-3.5-turbo"
	}

	log.Printf("[Main] Using API Base URL: %s", baseURL)
	log.Printf("[Main] Using Model: %s", model)

	// Create mocks directory if it doesn't exist
	mocksDir := "./mocks"
	if err := os.MkdirAll(mocksDir, 0755); err != nil {
		log.Fatalf("[Main] Failed to create mocks directory: %v", err)
	}
	log.Printf("[Main] Mocks directory ready: %s", mocksDir)

	// Initialize AI Service
	aiService, err := NewAIService(AIConfig{
		APIKey:  apiKey,
		BaseURL: baseURL,
		Model:   model,
	})
	if err != nil {
		log.Fatalf("[Main] Failed to initialize AI service: %v", err)
	}
	log.Printf("[Main] AI Service initialized successfully")

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	// CORS middleware
	app.Use(cors.New(cors.Config{
		AllowOrigins: "http://localhost:5173",
		AllowHeaders: "Origin, Content-Type, Accept",
		AllowMethods: "GET, POST, PUT, PATCH, DELETE, OPTIONS, HEAD",
	}))

	// Generate endpoint
	app.Post("/api/generate", func(c *fiber.Ctx) error {
		var req GenerateRequest
		if err := c.BodyParser(&req); err != nil {
			log.Printf("[API] Invalid request body: %v", err)
			return fiber.NewError(fiber.StatusBadRequest, "Invalid request body")
		}

		log.Printf("[API] New request - App: %s, Module: %s, Filename: %s, Method: %s, Status: %d",
			req.App, req.Module, req.Filename, req.Method, req.StatusCode)

		if req.Prompt == "" {
			log.Printf("[API] Empty prompt received")
			return fiber.NewError(fiber.StatusBadRequest, "Prompt is required")
		}

		// Set default filename
		if req.Filename == "" {
			req.Filename = "data.json"
		}

		// Ensure filename has .json extension
		if !strings.HasSuffix(req.Filename, ".json") {
			req.Filename += ".json"
		}

		// Validate and set defaults for endpoint configuration
		if req.Method == "" {
			req.Method = "GET"
		} else {
			req.Method = strings.ToUpper(req.Method)
			if err := ValidateMethod(req.Method); err != nil {
				log.Printf("[API] Invalid method: %v", err)
				return fiber.NewError(fiber.StatusBadRequest, err.Error())
			}
		}

		if req.StatusCode == 0 {
			req.StatusCode = 200
		} else {
			if err := ValidateStatusCode(req.StatusCode); err != nil {
				log.Printf("[API] Invalid status code: %v", err)
				return fiber.NewError(fiber.StatusBadRequest, err.Error())
			}
		}

		if req.Headers == nil {
			req.Headers = make(map[string]string)
		}

		if req.DelayMs < 0 {
			log.Printf("[API] Invalid delay: negative value")
			return fiber.NewError(fiber.StatusBadRequest, "delay_ms must be non-negative")
		}

		// Validate app and module names
		if err := validatePathSegment(req.App); err != nil {
			log.Printf("[API] Invalid app name: %v", err)
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}
		if err := validatePathSegment(req.Module); err != nil {
			log.Printf("[API] Invalid module name: %v", err)
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}

		// Build file path
		filePath, err := buildMockPath(mocksDir, req.App, req.Module, req.Filename)
		if err != nil {
			log.Printf("[API] Failed to build path: %v", err)
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}

		// Create directory structure if needed
		fileDir := filepath.Dir(filePath)
		if err := os.MkdirAll(fileDir, 0755); err != nil {
			log.Printf("[API] Failed to create directory %s: %v", fileDir, err)
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to create directory structure")
		}

		log.Printf("[API] Generating data for: %s", filePath)

		// Generate JSON using AI service
		jsonData, err := aiService.GenerateJSON(c.Context(), req.Prompt)
		if err != nil {
			log.Printf("[API] Failed to generate JSON: %v", err)
			return fiber.NewError(fiber.StatusInternalServerError, fmt.Sprintf("Failed to generate data: %v", err))
		}

		// Write data file
		if err := os.WriteFile(filePath, jsonData, 0644); err != nil {
			log.Printf("[API] Failed to write file %s: %v", filePath, err)
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to save generated data")
		}

		log.Printf("[API] Successfully saved data file: %s (%d bytes)", filePath, len(jsonData))

		// Create and save mock configuration
		mockConfig := MockConfig{
			Method:      req.Method,
			StatusCode:  req.StatusCode,
			Headers:     req.Headers,
			DelayMs:     req.DelayMs,
			Description: req.Description,
		}

		configPath := GetConfigPath(filePath)
		if err := SaveMockConfig(configPath, mockConfig); err != nil {
			log.Printf("[API] Failed to save config %s: %v", configPath, err)
			return fiber.NewError(fiber.StatusInternalServerError, "Failed to save endpoint configuration")
		}

		log.Printf("[API] Successfully saved config: %s (Method: %s, Status: %d, Delay: %dms)",
			configPath, mockConfig.Method, mockConfig.StatusCode, mockConfig.DelayMs)

		// Build URL
		mockURL := buildMockURL(req.App, req.Module, req.Filename)

		// Return response
		return c.JSON(GenerateResponse{
			URL:         mockURL,
			Data:        jsonData,
			App:         req.App,
			Module:      req.Module,
			Method:      mockConfig.Method,
			StatusCode:  mockConfig.StatusCode,
			Headers:     mockConfig.Headers,
			DelayMs:     mockConfig.DelayMs,
			Description: mockConfig.Description,
		})
	})

	// Setup dynamic mock routes
	if err := setupDynamicMockRoutes(app, mocksDir); err != nil {
		log.Fatalf("[Main] Failed to setup dynamic routes: %v", err)
	}

	// Setup route management endpoints
	setupRouteManagementEndpoints(app, mocksDir)

	// Health check endpoint
	app.Get("/health", func(c *fiber.Ctx) error {
		log.Printf("[Health] Health check requested")
		return c.JSON(fiber.Map{
			"status": "ok",
		})
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("[Main] ========================================")
	log.Printf("[Main] AI Mock Data Generator")
	log.Printf("[Main] Server starting on port %s", port)
	log.Printf("[Main] API endpoint: http://localhost:%s/api/generate", port)
	log.Printf("[Main] Health check: http://localhost:%s/health", port)
	log.Printf("[Main] Mocks directory: %s", mocksDir)
	log.Printf("[Main] ========================================")

	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("[Main] Failed to start server: %v", err)
	}
}
