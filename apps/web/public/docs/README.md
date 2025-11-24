# AI Mock Data Generator

A Monorepo application using **Moonrepo** that allows developers to generate realistic mock JSON data via AI, save it to physical files, and serve it as static API endpoints.

## 🎯 Overview

This project enables you to:

- Input a natural language prompt (e.g., "List of 5 users with name, email, and age")
- Generate realistic JSON data using OpenAI's GPT
- Save the data to a physical JSON file
- Access it as a static API endpoint

## 🏗️ Architecture

Built as a monorepo using **Moonrepo** with two main applications:

- **Package Manager:** pnpm
- **Monorepo Structure:**
  - `apps/web`: Frontend (React, Vite, TypeScript, TailwindCSS, Shadcn-UI).
  - `apps/api`: Backend (Go 1.21+, Fiber v2).
- **AI Provider:** OpenAI or OpenRouter.ai (supports multiple LLM models)
- **Data Flow:** CLI

## 📋 Prerequisites

- **Node.js** 20+
- **pnpm** 8+
- **Go** 1.21+
- **Moonrepo** CLI
- **OpenAI API Key**

## 🚀 Quick Start

### 1. Install Dependencies

```bash
# Install Moonrepo CLI (if not already installed)
npm install -g @moonrepo/cli

# Install root dependencies
pnpm install

# Install backend dependencies
cd apps/api
go mod download
cd ../..
```

### 2. Configure Environment

Create `.env` file in `apps/api`:

```bash
cp apps/api/.env.example apps/api/.env
```

Edit `apps/api/.env` and add your OpenAI API key:

```env
OPENAI_API_KEY=sk-your-actual-api-key-here
PORT=8080
```

> [!TIP] > **Want to use other AI models?** Check out [OPENROUTER.md](file:///Users/dira/sandbox/poc-api-mocking/OPENROUTER.md) to learn how to use OpenRouter.ai for access to GPT-4, Claude, Llama, Gemini, and more!

### 3. Run Development Servers

**Option 1: Using Moonrepo (Recommended)**

```bash
# Run both backend and frontend
moon run api:dev &
moon run web:dev
```

**Option 2: Manual**

```bash
# Terminal 1 - Backend
cd apps/api
go run main.go

# Terminal 2 - Frontend
cd apps/web
pnpm dev
```

### 4. Access the Application

- **Frontend**: http://localhost:5173
- **Backend API**: http://localhost:8080
- **Health Check**: http://localhost:8080/health

## 🐳 Docker Deployment

### Quick Start with Docker Compose

```bash
# Create environment file
cp apps/api/.env.example apps/api/.env
# Edit apps/api/.env and add your OpenAI API key

# Build and start services
docker-compose up -d

# View logs
docker-compose logs -f
```

**Access the application:**

- Frontend: http://localhost:3000
- Backend API: http://localhost:8080

### Production Deployment

```bash
# Use production compose file
docker-compose -f docker-compose.prod.yml up -d
```

See [DOCKER.md](file:///Users/dira/sandbox/poc-api-mocking/DOCKER.md) for complete Docker deployment guide.

## 🔄 CI/CD

The project includes a GitHub Actions workflow that:

- ✅ Runs tests on every push/PR
- ✅ Builds Docker images
- ✅ Pushes to GitHub Container Registry
- ✅ Runs integration tests

**Workflow file:** [.github/workflows/ci-cd.yml](file:///Users/dira/sandbox/poc-api-mocking/.github/workflows/ci-cd.yml)

## 📦 Project Structure

```
/
├── .moon/
│   ├── workspace.yml          # Moonrepo workspace config
│   └── toolchain.yml          # Node.js & pnpm config
├── apps/
│   ├── api/                   # Go Fiber Backend
│   │   ├── moon.yml
│   │   ├── main.go
│   │   ├── go.mod
│   │   ├── go.sum
│   │   ├── .env.example
│   │   └── mocks/             # Generated JSON files
│   └── web/                   # React Frontend
│       ├── moon.yml
│       ├── package.json
│       ├── vite.config.ts
│       ├── tailwind.config.js
│       └── src/
│           ├── App.tsx        # Main application
│           ├── components/ui/ # Shadcn UI components
│           └── lib/
├── package.json               # Root workspace config
└── moon.yml                   # Root moon config
```

## 🔧 API Endpoints

### POST `/api/generate`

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

### GET `/mocks/{filename}`

Access generated JSON files statically.

**Example:**

```
http://localhost:8080/mocks/users.json
```

### GET `/health`

Health check endpoint.

## ✨ Features

- **AI-Powered JSON Generation** - Describe data in natural language
- **Modular Organization** - Organize mocks by app and module
- **Configurable Endpoints** - HTTP method, status code, headers, delays
- **Professional UI** - 2-panel Postman-style interface with tabs
- **Static API Endpoints** - Generated files served as API routes
- **OpenRouter Support** - Use multiple AI models (GPT, Claude, Llama, Gemini)
- **Docker Ready** - Full containerization with docker-compose
- **CI/CD Pipeline** - GitHub Actions with automated testing
- **Dynamic Routing** - Automatic endpoint registration based on config

## 🎨 UI Design

The frontend features a professional 2-panel layout:

- **Left Panel** - Request configuration with tabs:

  - Request: Basic info (filename, app, module, prompt)
  - Headers: Custom HTTP headers (JSON format)
  - Configuration: Method, status code, delay, description

- **Right Panel** - Response display:
  - Status and method badges
  - Endpoint URL with copy/open actions
  - JSON data preview
  - Metadata (app/module)

## 🎨 Features

### Backend

- ✅ OpenAI GPT-3.5 integration
- ✅ Automatic JSON sanitization (strips markdown code blocks)
- ✅ Physical file storage in `./mocks` directory
- ✅ Static file serving for generated data
- ✅ CORS enabled for frontend
- ✅ Error handling and validation

### Frontend

- ✅ Modern UI with Shadcn components
- ✅ Real-time loading states
- ✅ JSON preview with syntax highlighting
- ✅ Direct API endpoint access
- ✅ Error handling and user feedback
- ✅ Responsive design

## 🧪 Testing

### Backend

```bash
# Test the generate endpoint
curl -X POST http://localhost:8080/api/generate \
  -H "Content-Type: application/json" \
  -d '{"prompt": "List of 3 products with name and price", "filename": "products.json"}'

# Access the generated file
curl http://localhost:8080/mocks/products.json
```

### Frontend

1. Open http://localhost:5173
2. Enter a filename (e.g., `users.json`)
3. Enter a prompt (e.g., "List of 5 users with name, email, and age")
4. Click "Generate Mock Data"
5. View the generated JSON and access the URL

## 📝 Building for Production

### Backend

```bash
# Using moon
moon run api:build

# Or directly
cd apps/api
go build -o ./bin/server main.go
```

The binary will be created at `apps/api/bin/server`.

### Frontend

```bash
# Using moon
moon run web:build

# Or directly
cd apps/web
pnpm build
```

The production bundle will be created in `apps/web/dist`.

## 🛠️ Technology Stack

### Backend

- [Go](https://go.dev/) 1.21+
- [Fiber v2](https://gofiber.io/) - Web framework
- [OpenAI Go SDK](https://github.com/sashabaranov/go-openai) - AI integration
- [godotenv](https://github.com/joho/godotenv) - Environment variables

### Frontend

- [React](https://react.dev/) 18
- [TypeScript](https://www.typescriptlang.org/)
- [Vite](https://vitejs.dev/) - Build tool
- [TailwindCSS](https://tailwindcss.com/) - Styling
- [Shadcn UI](https://ui.shadcn.com/) - UI components
- [Lucide Icons](https://lucide.dev/) - Icons

### Monorepo

- [Moonrepo](https://moonrepo.dev/) - Monorepo tooling
- [pnpm](https://pnpm.io/) - Package manager

## 📄 License

MIT

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 💡 Example Prompts

Try these prompts to get started:

- "List of 10 users with name, email, age, and address"
- "Array of 5 products with id, name, price, and category"
- "Blog posts with title, author, date, and content"
- "E-commerce orders with order_id, customer, items, and total"
- "Restaurant menu with categories and dishes"
