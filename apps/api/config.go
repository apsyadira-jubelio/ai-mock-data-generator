package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// MockConfig represents the configuration for a mock endpoint
type MockConfig struct {
	Method      string            `json:"method"`      // HTTP method (GET, POST, etc.)
	StatusCode  int               `json:"status_code"` // HTTP status code
	Headers     map[string]string `json:"headers"`     // Custom response headers
	DelayMs     int               `json:"delay_ms"`    // Response delay in milliseconds
	Description string            `json:"description"` // Optional description
}

// DefaultMockConfig returns a default configuration
func DefaultMockConfig() MockConfig {
	return MockConfig{
		Method:     "GET",
		StatusCode: 200,
		Headers:    make(map[string]string),
		DelayMs:    0,
	}
}

// SaveMockConfig saves the mock configuration to a file
func SaveMockConfig(configPath string, config MockConfig) error {
	// Ensure default headers
	if config.Headers == nil {
		config.Headers = make(map[string]string)
	}

	// Always set Content-Type if not specified
	if _, exists := config.Headers["Content-Type"]; !exists {
		config.Headers["Content-Type"] = "application/json"
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// LoadMockConfig loads the mock configuration from a file
func LoadMockConfig(configPath string) (MockConfig, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Return default config if file doesn't exist
			return DefaultMockConfig(), nil
		}
		return MockConfig{}, fmt.Errorf("failed to read config file: %w", err)
	}

	var config MockConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return MockConfig{}, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Apply defaults for missing fields
	if config.Method == "" {
		config.Method = "GET"
	}
	if config.StatusCode == 0 {
		config.StatusCode = 200
	}
	if config.Headers == nil {
		config.Headers = make(map[string]string)
	}

	return config, nil
}

// GetConfigPath returns the configuration file path for a given data file
func GetConfigPath(dataPath string) string {
	// Replace .json with .config.json
	if strings.HasSuffix(dataPath, ".json") {
		return strings.TrimSuffix(dataPath, ".json") + ".config.json"
	}
	return dataPath + ".config.json"
}

// ValidateMethod checks if the HTTP method is valid
func ValidateMethod(method string) error {
	validMethods := map[string]bool{
		"GET":     true,
		"POST":    true,
		"PUT":     true,
		"PATCH":   true,
		"DELETE":  true,
		"OPTIONS": true,
		"HEAD":    true,
	}

	method = strings.ToUpper(method)
	if !validMethods[method] {
		return fmt.Errorf("invalid HTTP method '%s': must be GET, POST, PUT, PATCH, DELETE, OPTIONS, or HEAD", method)
	}

	return nil
}

// ValidateStatusCode checks if the status code is valid
func ValidateStatusCode(code int) error {
	if code < 100 || code > 599 {
		return fmt.Errorf("invalid status code %d: must be between 100-599", code)
	}
	return nil
}

// MockEndpoint represents a complete mock endpoint with data and config
type MockEndpoint struct {
	Config   MockConfig `json:"config"`
	DataPath string     `json:"data_path"`
	URL      string     `json:"url"`
	App      string     `json:"app,omitempty"`
	Module   string     `json:"module,omitempty"`
	Filename string     `json:"filename"`
}

// LoadMockEndpoint loads both the data and configuration for a mock
func LoadMockEndpoint(dataPath string) (MockEndpoint, error) {
	configPath := GetConfigPath(dataPath)
	config, err := LoadMockConfig(configPath)
	if err != nil {
		return MockEndpoint{}, err
	}

	// Extract path components for URL
	// This is a simplified version - you might want to make this more robust
	relPath := filepath.Base(dataPath)

	return MockEndpoint{
		Config:   config,
		DataPath: dataPath,
		Filename: relPath,
	}, nil
}
