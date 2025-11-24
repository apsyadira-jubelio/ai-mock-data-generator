# Modular Routing System

The AI Mock Data Generator now supports a **modular routing structure** that allows multiple developers and teams to organize their mocked endpoints by app and module.

## 🎯 Overview

Mock endpoints can now be organized with the following structure:

```
/mocks/{app}/{module}/{endpoint}
```

- **app**: Application or team name (optional)
- **module**: Feature or module name (optional)
- **endpoint**: JSON filename

## 📁 File Organization

### Directory Structure

```json
mocks/
├── user-service/              # App
│   ├── auth/                  # Module
│   │   ├── login.json
│   │   └── logout.json
│   └── profile/               # Module
│       ├── get-user.json
│       └── update-user.json
├── payment-service/           # App
│   └── checkout/              # Module
│       ├── init-payment.json
│       └── confirm-payment.json
└── shared/                    # App
    └── common/                # Module
        └── config.json
```

### URL Mapping

| File Path                            | URL                                   | Use Case                    |
| ------------------------------------ | ------------------------------------- | --------------------------- |
| `mocks/data.json`                    | `/mocks/data.json`                    | Simple mock (no app/module) |
| `mocks/user-service/users.json`      | `/mocks/user-service/users.json`      | App-level mock              |
| `mocks/user-service/auth/login.json` | `/mocks/user-service/auth/login.json` | Module-specific mock        |

---

## 🚀 API Endpoints

### 1. Generate Mock

**POST** `/api/generate`

Generate a new mock endpoint with optional app/module organization.

**Request Body:**

```json
{
  "prompt": "List of 5 users with id, name, and email",
  "filename": "users.json",
  "app": "user-service", // Optional
  "module": "auth" // Optional
}
```

**Response:**

```json
{
  "url": "/mocks/user-service/auth/users.json",
  "app": "user-service",
  "module": "auth",
  "data": [
    {"id": 1, "name": "John Doe", "email": "john@example.com"},
    ...
  ]
}
```

**Examples:**

```bash
# Simple mock (no organization)
curl -X POST http://localhost:8080/api/generate \
  -H "Content-Type: application/json" \
  -d '{
    "prompt": "Product catalog with 10 items",
    "filename": "products.json"
  }'
# URL: /mocks/products.json

# App-level mock
curl -X POST http://localhost:8080/api/generate \
  -H "Content-Type: application/json" \
  -d '{
    "prompt": "User authentication response",
    "filename": "login.json",
    "app": "user-service"
  }'
# URL: /mocks/user-service/login.json

# Module-specific mock
curl -X POST http://localhost:8080/api/generate \
  -H "Content-Type: application/json" \
  -d '{
    "prompt": "Payment checkout response",
    "filename": "init-payment.json",
    "app": "payment-service",
    "module": "checkout"
  }'
# URL: /mocks/payment-service/checkout/init-payment.json
```

---

### 2. List All Mocks

**GET** `/api/mocks`

List all registered mocks with their organization structure.

**Response:**

```json
{
  "total": 15,
  "apps": ["user-service", "payment-service", "shared"],
  "modules": {
    "user-service": ["auth", "profile"],
    "payment-service": ["checkout", "refund"],
    "shared": ["common"]
  },
  "mocks": [
    {
      "url": "/mocks/user-service/auth/login.json",
      "file_path": "user-service/auth/login.json",
      "app": "user-service",
      "module": "auth",
      "filename": "login.json",
      "size": 1024
    },
    ...
  ]
}
```

**Example:**

```bash
curl http://localhost:8080/api/mocks
```

---

### 3. Get Mock Content

**GET** `/api/mocks/content?app={app}&module={module}&filename={filename}`

Retrieve the JSON content of a specific mock.

**Query Parameters:**

- `filename` (required): The JSON filename
- `app` (optional): App name
- `module` (optional): Module name

**Example:**

```bash
# Get simple mock
curl http://localhost:8080/api/mocks/content?filename=products.json

# Get app-level mock
curl http://localhost:8080/api/mocks/content?app=user-service&filename=users.json

# Get module-specific mock
curl "http://localhost:8080/api/mocks/content?app=user-service&module=auth&filename=login.json"
```

---

### 4. Delete Mock

**DELETE** `/api/mocks?app={app}&module={module}&filename={filename}`

Delete a specific mock file.

**Query Parameters:**

- `filename` (required): The JSON filename
- `app` (optional): App name
- `module` (optional): Module name

**Response:**

```json
{
  "message": "Mock deleted successfully",
  "file": "user-service/auth/login.json"
}
```

**Example:**

```bash
# Delete simple mock
curl -X DELETE http://localhost:8080/api/mocks?filename=products.json

# Delete module-specific mock
curl -X DELETE "http://localhost:8080/api/mocks?app=user-service&module=auth&filename=login.json"
```

---

### 5. Access Mock Data

**GET** `/mocks/{app}/{module}/{filename}`

Access the mock JSON data directly (static file serving).

**Examples:**

```bash
# Simple mock
curl http://localhost:8080/mocks/products.json

# App-level mock
curl http://localhost:8080/mocks/user-service/users.json

# Module-specific mock
curl http://localhost:8080/mocks/user-service/auth/login.json
```

---

## 📋 Naming Rules

### Valid Names

App and module names must follow these rules:

- ✅ Alphanumeric characters: `a-z`, `A-Z`, `0-9`
- ✅ Hyphens: `-`
- ✅ Underscores: `_`

### Examples

**Valid:**

- `user-service`
- `payment_module`
- `v2-api`
- `AuthModule`

**Invalid:**

- `user/service` (contains `/`)
- `my service` (contains space)
- `../etc` (directory traversal)
- `user@service` (special characters)

---

## 🏢 Team Workflow

### Scenario: Multiple Teams

**Team Structure:**

- **Frontend Team**: Building web app
- **Backend Team**: Building API services
- **Mobile Team**: Building mobile app

**Organization:**

```javascript
// Frontend Team
POST /api/generate {
  "app": "frontend",
  "module": "auth",
  "filename": "login-response.json",
  "prompt": "Login response with token and user info"
}

// Backend Team
POST /api/generate {
  "app": "backend",
  "module": "users",
  "filename": "user-list.json",
  "prompt": "List of 20 users for testing"
}

// Mobile Team
POST /api/generate {
  "app": "mobile",
  "module": "push-notifications",
  "filename": "notification-payload.json",
  "prompt": "Push notification payload structure"
}
```

**Result:**

```
mocks/
├── frontend/
│   └── auth/
│       └── login-response.json
├── backend/
│   └── users/
│       └── user-list.json
└── mobile/
    └── push-notifications/
        └── notification-payload.json
```

---

## 💡 Best Practices

### 1. **Organize by Feature**

```
app: "e-commerce"
modules: ["auth", "products", "checkout", "payments"]
```

### 2. **Use Descriptive Names**

```
✅ GET /mocks/user-service/auth/login-success.json
❌ GET /mocks/us/a/l.json
```

### 3. **Separate Environments**

```
app: "api-staging"
app: "api-production"
app: "api-development"
```

### 4. **Version Your APIs**

```
module: "v1"
module: "v2"
module: "v3-beta"
```

### 5. **Group Related Endpoints**

```
app: "payment-gateway"
modules: ["stripe", "paypal", "crypto"]
```

---

## 🔍 Discovery

### List All Apps

```bash
curl http://localhost:8080/api/mocks | jq '.apps'
```

### List Modules for an App

```bash
curl http://localhost:8080/api/mocks | jq '.modules["user-service"]'
```

### Find All Mocks for a Module

```bash
curl http://localhost:8080/api/mocks | \
  jq '.mocks[] | select(.module == "auth")'
```

---

## 🛠️ Integration

### Frontend Example (React)

```typescript
const generateMock = async () => {
  const response = await fetch("http://localhost:8080/api/generate", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      app: "frontend",
      module: "auth",
      filename: "login.json",
      prompt: "Login response with JWT token and user profile",
    }),
  });

  const { url, data } = await response.json();
  console.log("Mock created at:", url);

  // Use the mock data
  const mockData = await fetch(`http://localhost:8080${url}`).then((r) =>
    r.json()
  );
};
```

### Backend Example (Node.js)

```javascript
const axios = require("axios");

// Generate mock
const { data } = await axios.post("http://localhost:8080/api/generate", {
  app: "api-server",
  module: "database",
  filename: "users-query.json",
  prompt: "Database query result with 50 users",
});

console.log("Access mock at:", data.url);

// List all mocks for this app
const mocks = await axios.get("http://localhost:8080/api/mocks");
const myMocks = mocks.data.mocks.filter((m) => m.app === "api-server");
```

---

## 📊 Use Cases

### 1. **Microservices Development**

Each service has its own app namespace:

- `app: "auth-service"`
- `app: "user-service"`
- `app: "payment-service"`

### 2. **Feature Branch Testing**

Organize by feature:

- `module: "feature-new-checkout"`
- `module: "feature-social-login"`

### 3. **API Versioning**

Separate versions:

- `module: "v1"`
- `module: "v2"`
- `module: "v3-beta"`

### 4. **Multi-Tenant Apps**

Organize by tenant:

- `app: "client-a"`
- `app: "client-b"`

### 5. **Integration Testing**

Group by test suite:

- `module: "integration-suite-1"`
- `module: "e2e-tests"`

---

## 🎯 Summary

The modular routing system provides:

✅ **Flexible Organization** - Apps, modules, or flat structure
✅ **Team Isolation** - Each team has their own namespace
✅ **Easy Discovery** - List all apps, modules, and mocks
✅ **RESTful Management** - Full CRUD operations
✅ **Scalable** - Supports large teams and projects
✅ **Backward Compatible** - Flat structure still works

Get started: Simply add `app` and `module` fields to your generate requests! 🚀
