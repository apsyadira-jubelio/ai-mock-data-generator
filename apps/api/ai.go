package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

// AIConfig holds configuration for the AI service
type AIConfig struct {
	APIKey  string
	BaseURL string
	Model   string
}

// AIService handles AI-powered JSON generation
type AIService struct {
	client *openai.Client
	model  string
}

// NewAIService creates a new AI service with the given configuration
func NewAIService(config AIConfig) (*AIService, error) {
	if config.APIKey == "" {
		return nil, fmt.Errorf("API key is required")
	}

	// Set defaults
	if config.BaseURL == "" {
		config.BaseURL = "https://api.openai.com/v1"
	}
	if config.Model == "" {
		config.Model = openai.GPT3Dot5Turbo
	}

	// Initialize OpenAI client
	clientConfig := openai.DefaultConfig(config.APIKey)
	if config.BaseURL != "" && config.BaseURL != "https://api.openai.com/v1" {
		clientConfig.BaseURL = config.BaseURL
		log.Printf("[AI Service] Using custom API endpoint: %s", config.BaseURL)
	}

	client := openai.NewClientWithConfig(clientConfig)

	log.Printf("[AI Service] Initialized with model: %s", config.Model)

	return &AIService{
		client: client,
		model:  config.Model,
	}, nil
}

// GenerateJSON generates JSON data based on the user's prompt
func (s *AIService) GenerateJSON(ctx context.Context, userPrompt string) (json.RawMessage, error) {
	log.Printf("[AI Service] Generating JSON for prompt: %.100s...", userPrompt)

	// System prompt with strict instructions
	systemPrompt := `You are a JSON data generator API. Your ONLY purpose is to generate valid JSON data based on user requests.

STRICT RULES:
1. You MUST output ONLY valid JSON - no explanations, no markdown, no text
2. Do NOT wrap output in markdown code blocks (no backtick-json blocks)
3. Do NOT include any explanatory text before or after the JSON
4. Generate realistic, varied, and properly formatted data
5. Use proper JSON data types (strings, numbers, booleans, arrays, objects)
6. All strings must be properly escaped
7. Ensure all brackets and braces are balanced
8. Follow the user's requested structure exactly

EXAMPLES:
User: "List of 3 users"
You: [{"id":1,"name":"John Doe","email":"john@example.com"},{"id":2,"name":"Jane Smith","email":"jane@example.com"},{"id":3,"name":"Bob Johnson","email":"bob@example.com"}]

User: "Product with details"
You: {"id":101,"name":"Laptop","price":999.99,"inStock":true,"tags":["electronics","computers"]}

Remember: Output ONLY the JSON data, nothing else. Your response must be parseable by JSON.parse().`

	// Create chat completion request
	resp, err := s.client.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model: s.model,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleSystem,
					Content: systemPrompt,
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: userPrompt,
				},
			},
			Temperature: 0.7,
		},
	)

	if err != nil {
		log.Printf("[AI Service] Error calling API: %v", err)
		return nil, fmt.Errorf("failed to generate data from AI: %w", err)
	}

	if len(resp.Choices) == 0 {
		log.Printf("[AI Service] No response from API")
		return nil, fmt.Errorf("no response from AI")
	}

	// Get the generated content
	content := resp.Choices[0].Message.Content
	log.Printf("[AI Service] Received response (%d chars)", len(content))

	// Sanitize the output: remove markdown code blocks if present
	content = sanitizeJSON(content)
	log.Printf("[AI Service] Sanitized response (%d chars)", len(content))

	// Validate JSON
	var jsonData interface{}
	if err := json.Unmarshal([]byte(content), &jsonData); err != nil {
		log.Printf("[AI Service] Invalid JSON received: %v", err)
		log.Printf("[AI Service] Content preview: %.200s...", content)
		return nil, fmt.Errorf("generated content is not valid JSON: %w", err)
	}

	log.Printf("[AI Service] Successfully generated and validated JSON")

	// Pretty print JSON
	prettyJSON, err := json.MarshalIndent(jsonData, "", "  ")
	if err != nil {
		log.Printf("[AI Service] Error formatting JSON: %v", err)
		return nil, fmt.Errorf("failed to format JSON: %w", err)
	}

	return prettyJSON, nil
}

// sanitizeJSON removes markdown code blocks and extra whitespace
func sanitizeJSON(content string) string {
	content = strings.TrimSpace(content)

	// Remove markdown code blocks (```json ... ``` or ``` ... ```)
	if strings.HasPrefix(content, "```") {
		log.Printf("[AI Service] Removing markdown code blocks")
		lines := strings.Split(content, "\n")
		if len(lines) > 2 {
			// Remove first line (```json or ```)
			lines = lines[1:]
			// Remove last line if it's ```
			if strings.TrimSpace(lines[len(lines)-1]) == "```" {
				lines = lines[:len(lines)-1]
			}
			content = strings.Join(lines, "\n")
		}
	}

	// Remove any leading/trailing text that's not JSON
	// Find the first { or [ and last } or ]
	start := -1
	end := -1

	for i, char := range content {
		if char == '{' || char == '[' {
			start = i
			break
		}
	}

	for i := len(content) - 1; i >= 0; i-- {
		if content[i] == '}' || content[i] == ']' {
			end = i + 1
			break
		}
	}

	if start >= 0 && end > start {
		content = content[start:end]
		log.Printf("[AI Service] Extracted JSON content from position %d to %d", start, end)
	}

	return strings.TrimSpace(content)
}
