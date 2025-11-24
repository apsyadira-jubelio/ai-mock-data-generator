# Quick Setup Guide

## 🚀 Get Started in 3 Steps

### 1. Install Dependencies

```bash
# From project root
pnpm install

# Download Go packages
cd apps/api
go mod download
cd ../..
```

### 2. Configure OpenAI API Key

```bash
# Copy environment template
cp apps/api/.env.example apps/api/.env

# Edit apps/api/.env and add your OpenAI API key:
# OPENAI_API_KEY=sk-your-actual-key-here
```

Get your API key from: https://platform.openai.com/api-keys

### 3. Run the Application

```bash
# Terminal 1 - Start Backend
moon run api:dev

# Terminal 2 - Start Frontend
moon run web:dev
```

Then open: http://localhost:5173

---

## 🎯 Using the Application

1. Enter a filename (e.g., `users.json`)
2. Enter a prompt describing the data you want:
   - "List of 5 users with name, email, and age"
   - "Array of 10 products with id, name, price"
   - "Blog posts with title, author, and content"
3. Click "Generate Mock Data"
4. View the generated JSON and copy the API URL
5. Access your mock data at `http://localhost:8080/mocks/{filename}`

---

## 📚 Example Prompts

**Users:**

```
List of 10 users with name, email, age, address, and phone number
```

**Products:**

```
Array of 20 e-commerce products with id, name, price, category, description, and image URL
```

**Blog Posts:**

```
5 blog posts with title, author, date, content, and tags
```

**API Responses:**

```
REST API response for user profile with id, username, email, avatar, bio, and social links
```

---

## 🛠️ Common Commands

```bash
# Build backend
moon run api:build

# Build frontend
moon run web:build

# Test backend health
curl http://localhost:8080/health

# Generate data via API
curl -X POST http://localhost:8080/api/generate \
  -H "Content-Type: application/json" \
  -d '{"prompt": "List of 3 users", "filename": "test.json"}'
```

---

## 📂 Generated Files

All generated JSON files are saved in:

```
apps/api/mocks/{filename}.json
```

These files are automatically served as static endpoints at:

```
http://localhost:8080/mocks/{filename}
```

---

## 🔧 Troubleshooting

**Backend won't start:**

- Check if you've added your OpenAI API key to `apps/api/.env`
- Ensure port 8080 is not in use

**Frontend won't start:**

- Check if port 5173 is not in use
- Run `pnpm install` to ensure all dependencies are installed

**CORS errors:**

- Make sure both backend (8080) and frontend (5173) are running
- Check CORS settings in `apps/api/main.go`

**"Invalid JSON" error:**

- Try rephrasing your prompt to be more specific
- The AI will occasionally generate invalid JSON; try again

---

## 📖 Full Documentation

See [README.md](file:///Users/dira/sandbox/poc-api-mocking/README.md) for complete documentation.
