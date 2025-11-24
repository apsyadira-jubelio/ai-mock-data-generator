# AI Mock Data Generator - Backend

Go Fiber REST API for generating mock JSON data using OpenAI.

## Setup

1. Copy `.env.example` to `.env`:

   ```bash
   cp .env.example .env
   ```

2. Add your API key to `.env`:

   **Option 1: Using OpenAI (default)**

   ```
   OPENAI_API_KEY=sk-your-openai-key
   ```

   **Option 2: Using OpenRouter.ai (recommended for multiple models)**

   ```
   OPENAI_API_KEY=sk-or-v1-your-openrouter-key
   OPENAI_BASE_URL=https://openrouter.ai/api/v1
   OPENAI_MODEL=openai/gpt-3.5-turbo
   ```

   Get your OpenRouter API key from: https://openrouter.ai/keys

   See all available models: https://openrouter.ai/models

3. Install dependencies:
   ```bash
   go mod download
   ```

## Development

Run the development server:

```bash
# Using moon
moon run api:dev

# Or directly with Go
go run main.go
```

The server will start on http://localhost:8080

## API Endpoints

### POST /api/generate

Generate mock JSON data from a prompt.

**Request:**

```json
{
  "prompt": "List of 5 users with name, email, and age",
  "filename": "users.json"
}
```

**Response:**

```json
{
  "url": "/mocks/users.json",
  "data": {
    /* generated JSON */
  }
}
```

### GET /mocks/{filename}

Access generated JSON files statically.

### GET /health

Health check endpoint.

## Build

```bash
# Using moon
moon run api:build

# Or directly with Go
go build -o ./bin/server main.go
```

The binary will be created at `./bin/server`.
