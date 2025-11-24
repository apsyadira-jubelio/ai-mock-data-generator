Berikut adalah file **Markdown (`INSTRUCTION.md`)** yang dirancang khusus untuk diberikan kepada **AI Agent** (seperti Cursor AI, GitHub Copilot Workspace, atau ChatGPT) agar dapat men-generate project ini secara otomatis dan terstruktur.

Kamu bisa menyalin konten di bawah ini dan memberikannya sebagai prompt ke AI Agent pilihanmu.

---

# AI API Mocking Generator - Project Instructions

## 1\. Project Overview

Build a Monorepo application using **Moonrepo**. The application is an AI-powered Mock Data Generator.

- **Goal:** Allow developers to input a prompt (e.g., "List of 5 users"), generate JSON data via AI, save it to a physical JSON file in the backend, and serve it as a static API endpoint.
- **Monorepo Tool:** Moonrepo (`moon`).

## 2\. Tech Stack & Architecture

- **Package Manager:** pnpm
- **Monorepo Structure:**
  - `apps/web`: Frontend (React, Vite, TypeScript, TailwindCSS, Shadcn-UI).
  - `apps/api`: Backend (Go 1.21+, Fiber v2).
- **AI Provider:** OpenAI (API Key required via `.env`).
- **Data Flow:**
  1.  Frontend sends `prompt` + `filename` to Backend.
  2.  Backend calls OpenAI to generate JSON.
  3.  Backend **writes the file** to `./mocks/{filename}.json`.
  4.  Backend returns the file URL (e.g., `http://localhost:8080/mocks/{filename}.json`).

## 3\. Directory Structure

Ensure the project follows this Moonrepo structure:

```text
/
├── .moon/
│   ├── workspace.yml
│   └── toolchain.yml
├── apps/
│   ├── web/ (Vite + React)
│   │   ├── moon.yml
│   │   └── ...
│   └── api/ (Go Fiber)
│       ├── moon.yml
│       ├── main.go
│       └── mocks/ (Storage for generated JSON)
├── package.json
└── moon.yml
```

---

## 4\. Implementation Steps

### Step 1: Moonrepo Configuration

**Action:** Configure the root `.moon` folder.

1.  **`.moon/workspace.yml`**:
    - Define `projects`: `web: 'apps/web'`, `api: 'apps/api'`.
2.  **`.moon/toolchain.yml`**:
    - Enable `node` (version 20+, pnpm).
    - Note: Go will be treated as a `system` command for tasks.

### Step 2: Backend Implementation (`apps/api`)

**Action:** Create a Go Fiber application.

1.  **Setup:**
    - Initialize `go mod init github.com/yourname/ai-mocker`.
    - Install: `github.com/gofiber/fiber/v2`, `github.com/gofiber/fiber/v2/middleware/cors`, `github.com/sashabaranov/go-openai`.
2.  **`apps/api/moon.yml`**:
    - Task `dev`: `go run main.go` (local: true).
    - Task `build`: `go build -o ./bin/server main.go`.
3.  **Core Logic (`main.go`):**
    - **Route `POST /api/generate`**:
      - Accept JSON: `{ "prompt": string, "filename": string }`.
      - Call OpenAI Chat Completion.
      - **System Prompt:** "You are a JSON generator. Output ONLY valid JSON. Do not use Markdown blocks. Do not explain."
      - **File Operation:** Save the resulting JSON string to `./mocks/<filename>.json`. Ensure the folder exists.
      - Return JSON: `{ "url": "/mocks/<filename>.json", "data": ... }`.
    - **Route Static**:
      - Serve the `./mocks` folder at the `/mocks` endpoint using `app.Static`.
    - **CORS**: Enable CORS to allow requests from `localhost:5173` (Frontend).

### Step 3: Frontend Implementation (`apps/web`)

**Action:** Create a React Vite application with Shadcn UI.

1.  **Setup:**
    - Initialize Vite (React + TS).
    - Install TailwindCSS.
    - Initialize Shadcn UI (`npx shadcn-ui@latest init`).
    - Add components: `button`, `textarea`, `input`, `card`, `toast` (optional).
2.  **`apps/web/moon.yml`**:
    - Task `dev`: `vite` (local: true).
    - Task `build`: `vite build`.
3.  **UI Layout:**
    - Create a clean dashboard.
    - **Input 1:** `Filename` (Input field, default: `data.json`).
    - **Input 2:** `Prompt` (Textarea, large).
    - **Action:** "Generate" button.
    - **Display:**
      - Show "Loading..." state during generation.
      - On success, show a Success Card containing:
        - The Clickable URL to the generated JSON.
        - A code block preview of the JSON content.

### Step 4: Environment Variables

Create a root `.env` or app-specific `.env` handling:

- `OPENAI_API_KEY`: Required for the backend to function.

---

## 5\. Verification Checklist for AI Agent

When generating code, ensure:

- [ ] The backend **must** strictly sanitize the AI output to ensure it is valid JSON before saving (e.g., strip \`\`\`json markdown tags).
- [ ] The backend **must** have the `./mocks` directory created automatically if it doesn't exist.
- [ ] The frontend **must** handle CORS errors gracefully.
- [ ] Moonrepo tasks must be runnable via `moon run :dev` to start both services.

---

**Instruction to Agent:**
Please generate the project structure and the code files based on the specifications above. Start by setting up the Moonrepo configuration, then the Backend, and finally the Frontend.
