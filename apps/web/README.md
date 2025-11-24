# AI Mock Data Generator - Frontend

React application with Vite, TypeScript, TailwindCSS, and Shadcn UI.

## Setup

1. Install dependencies:
   ```bash
   pnpm install
   ```

## Development

Run the development server:

```bash
# Using moon
moon run web:dev

# Or directly with npm
pnpm dev
```

The app will start on http://localhost:5173

## Build

```bash
# Using moon
moon run web:build

# Or directly with npm
pnpm build
```

The production bundle will be created in the `dist` directory.

## Features

- **Mock Data Generation**: Enter a prompt to generate realistic JSON data
- **File Management**: Specify custom filenames for generated files
- **Real-time Preview**: View generated JSON data immediately
- **API Access**: Get direct URLs to access generated files as static endpoints
- **Modern UI**: Built with Shadcn UI components and TailwindCSS

## Tech Stack

- React 18
- TypeScript
- Vite
- TailwindCSS
- Shadcn UI
- Lucide Icons
