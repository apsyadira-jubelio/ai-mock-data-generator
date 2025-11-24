# AI Mock Data Generator

A powerful monorepo application for generating mock JSON data using AI. Create realistic mock endpoints with natural language prompts and serve them as static API routes.

## 📚 Documentation

All documentation has been moved to the [`docs/`](./docs) directory:

- **[README](./docs/README.md)** - Main documentation
- **[Setup Guide](./docs/SETUP.md)** - Quick start and installation
- **[Routing Guide](./docs/ROUTING.md)** - Modular routing system
- **[Endpoints Configuration](./docs/ENDPOINTS.md)** - HTTP methods, headers, status codes
- **[OpenRouter Integration](./docs/OPENROUTER.md)** - Multi-model AI support
- **[Docker Deployment](./docs/DOCKER.md)** - Containerization guide

## 🚀 Quick Start

```bash
# Install dependencies
pnpm install

# Set up environment
cp apps/api/.env.example apps/api/.env
# Add your OPENAI_API_KEY

# Start backend
moon run api:dev

# Start frontend
moon run web:dev
```

Visit `http://localhost:5173` to access the generator, or `http://localhost:5173/docs/readme` for interactive documentation.

## ✨ Key Features

- 🤖 AI-powered JSON generation
- 📁 Modular organization (app/module structure)
- ⚙️ Configurable endpoints (methods, status codes, headers, delays)
- 🎨 Professional 2-panel UI
- 📖 Built-in documentation viewer
- 🐳 Docker support
- 🔄 CI/CD pipeline

## 📦 Project Structure

```
.
├── apps/
│   ├── api/          # Go Fiber backend
│   └── web/          # React frontend
├── docs/             # Documentation
└── .github/          # CI/CD workflows
```

## 📄 License

MIT
