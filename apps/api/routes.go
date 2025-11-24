package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// validatePathSegment validates app/module names
func validatePathSegment(segment string) error {
	if segment == "" {
		return nil // Optional field
	}

	// Only allow alphanumeric, hyphens, and underscores
	validName := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	if !validName.MatchString(segment) {
		return fmt.Errorf("invalid name '%s': only alphanumeric, hyphens, and underscores allowed", segment)
	}

	// Prevent directory traversal
	if strings.Contains(segment, "..") || strings.Contains(segment, "/") || strings.Contains(segment, "\\") {
		return fmt.Errorf("invalid name '%s': directory traversal not allowed", segment)
	}

	return nil
}

// buildMockPath constructs the file path based on app, module, and filename
func buildMockPath(baseDir, app, module, filename string) (string, error) {
	// Validate segments
	if err := validatePathSegment(app); err != nil {
		return "", err
	}
	if err := validatePathSegment(module); err != nil {
		return "", err
	}

	// Build path segments
	var pathSegments []string
	pathSegments = append(pathSegments, baseDir)

	if app != "" {
		pathSegments = append(pathSegments, app)
	}
	if module != "" {
		pathSegments = append(pathSegments, module)
	}

	pathSegments = append(pathSegments, filename)

	return filepath.Join(pathSegments...), nil
}

// buildMockURL constructs the URL path for accessing a mock (without .json extension)
func buildMockURL(app, module, filename string) string {
	parts := []string{"/mocks"}

	if app != "" {
		parts = append(parts, app)
	}
	if module != "" {
		parts = append(parts, module)
	}

	// Remove .json extension from filename for cleaner URLs
	cleanFilename := strings.TrimSuffix(filename, ".json")
	parts = append(parts, cleanFilename)

	return strings.Join(parts, "/")
}
