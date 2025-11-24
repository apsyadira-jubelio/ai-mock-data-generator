# Configurable Mock Endpoints

The AI Mock Data Generator now supports **full endpoint configuration**, allowing you to customize HTTP methods, status codes, headers, and response delays for each mock endpoint.

## 🎯 Overview

Each mock endpoint can be configured with:

- **HTTP Method**: GET, POST, PUT, PATCH, DELETE, OPTIONS, HEAD
- **Status Code**: Any valid HTTP status code (100-599)
- **Custom Headers**: Add any response headers you need
- **Response Delay**: Simulate network latency (in milliseconds)
- **Description**: Document what the endpoint does

## 📁 File Structure

For each mock endpoint, two files are created:

```
mocks/
├── users.json              # JSON data
└── users.config.json       # Endpoint configuration
```

### Example Configuration File

**users.config.json:**

```json
{
  "method": "GET",
  "status_code": 200,
  "headers": {
    "Content-Type": "application/json",
    "Cache-Control": "max-age=3600",
    "X-API-Version": "v1"
  },
  "delay_ms": 500,
  "description": "Returns a list of active users"
}
```

---

## 🚀 Creating Configured Endpoints

### API Request

**POST** `/api/generate`

```json
{
  "prompt": "List of 5 users with name and email",
  "filename": "users.json",
  "method": "GET",
  "status_code": 200,
  "headers": {
    "Cache-Control": "no-cache",
    "X-Rate-Limit": "100"
  },
  "delay_ms": 300,
  "description": "User list endpoint"
}
```

**Response:**

```json
{
  "url": "/mocks/users.json",
  "data": [...],
  "method": "GET",
  "status_code": 200,
  "headers": {
    "Content-Type": "application/json",
    "Cache-Control": "no-cache",
    "X-Rate-Limit": "100"
  },
  "delay_ms": 300,
  "description": "User list endpoint"
}
```

---

## 📊 Configuration Options

### HTTP Method

Supported methods:

- `GET` - Retrieve data (default)
- `POST` - Create resources
- `PUT` - Update/replace resources
- `PATCH` - Partial updates
- `DELETE` - Delete resources
- `OPTIONS` - CORS preflight
- `HEAD` - Headers only

**Example:**

```bash
curl -X POST http://localhost:8080/api/generate \
  -H "Content-Type: application/json" \
  -d '{
    "prompt": "User creation response",
    "filename": "create-user.json",
    "method": "POST",
    "status_code": 201
  }'
```

**Access:**

```bash
curl -X POST http://localhost:8080/mocks/create-user.json
# Returns 201 Created
```

---

### Status Code

Any valid HTTP status code (100-599):

| Code | Meaning      | Use Case                |
| ---- | ------------ | ----------------------- |
| 200  | OK           | Successful requests     |
| 201  | Created      | Resource creation       |
| 204  | No Content   | Successful deletion     |
| 400  | Bad Request  | Validation errors       |
| 401  | Unauthorized | Authentication required |
| 403  | Forbidden    | Permission denied       |
| 404  | Not Found    | Resource not found      |
| 500  | Server Error | Simulate server errors  |

**Example - Error Response:**

```bash
curl -X POST http://localhost:8080/api/generate \
  -H "Content-Type: application/json" \
  -d '{
    "prompt": "Error response with message and code",
    "filename": "not-found-error.json",
    "method": "GET",
    "status_code": 404
  }'
```

---

### Custom Headers

Add any HTTP headers to responses:

**Common Headers:**

```json
{
  "headers": {
    "Content-Type": "application/json",
    "Cache-Control": "no-cache",
    "X-Rate-Limit": "100",
    "X-Rate-Limit-Remaining": "95",
    "X-API-Version": "v2",
    "ETag": "abc123",
    "Last-Modified": "Wed, 24 Nov 2025 12:00:00 GMT"
  }
}
```

**CORS Headers:**

```json
{
  "headers": {
    "Access-Control-Allow-Origin": "*",
    "Access-Control-Allow-Methods": "GET, POST, PUT, DELETE",
    "Access-Control-Allow-Headers": "Content-Type, Authorization"
  }
}
```

---

### Response Delay

Simulate network latency for testing:

- `0` ms - No delay (default)
- `100-500` ms - Fast network
- `500-2000` ms - Normal network
- `2000+` ms - Slow network

**Example:**

```json
{
  "delay_ms": 1500
}
```

**Use Cases:**

- Test loading states in UI
- Simulate slow networks
- Test timeout handling
- Verify race conditions

---

## 💡 Common Scenarios

### 1. **RESTful API Endpoints**

```bash
# GET - List users
POST /api/generate {
  "prompt": "Array of 10 users",
  "filename": "users.json",
  "method": "GET",
  "status_code": 200
}

# POST - Create user
POST /api/generate {
  "prompt": "User creation response with id and created_at",
  "filename": "create-user.json",
  "method": "POST",
  "status_code": 201,
  "headers": {"Location": "/users/123"}
}

# PUT - Update user
POST /api/generate {
  "prompt": "Updated user object",
  "filename": "update-user.json",
  "method": "PUT",
  "status_code": 200
}

# DELETE - Delete user
POST /api/generate {
  "prompt": "Empty success response",
  "filename": "delete-user.json",
  "method": "DELETE",
  "status_code": 204
}
```

---

### 2. **Error Responses**

```bash
# 400 Bad Request
POST /api/generate {
  "prompt": "Validation error with field errors array",
  "filename": "validation-error.json",
  "method": "POST",
  "status_code": 400
}

# 401 Unauthorized
POST /api/generate {
  "prompt": "Authentication error message",
  "filename": "auth-error.json",
  "method": "GET",
  "status_code": 401,
  "headers": {"WWW-Authenticate": "Bearer"}
}

# 404 Not Found
POST /api/generate {
  "prompt": "Resource not found error",
  "filename": "not-found.json",
  "method": "GET",
  "status_code": 404
}

# 500 Server Error
POST /api/generate {
  "prompt": "Internal server error message",
  "filename": "server-error.json",
  "method": "GET",
  "status_code": 500
}
```

---

### 3. **Testing Network Conditions**

```bash
# Fast API (100ms)
POST /api/generate {
  "prompt": "Quick response data",
  "filename": "fast.json",
  "delay_ms": 100
}

# Slow API (3 seconds)
POST /api/generate {
  "prompt": "Slow loading data",
  "filename": "slow.json",
  "delay_ms": 3000
}

# Timeout simulation (10 seconds)
POST /api/generate {
  "prompt": "Timeout test data",
  "filename": "timeout.json",
  "delay_ms": 10000
}
```

---

### 4. **API Versioning**

```bash
# V1 endpoint
POST /api/generate {
  "prompt": "User data v1 format",
  "filename": "users-v1.json",
  "method": "GET",
  "headers": {"X-API-Version": "1.0"}
}

# V2 endpoint (breaking changes)
POST /api/generate {
  "prompt": "User data v2 format with new fields",
  "filename": "users-v2.json",
  "method": "GET",
  "headers": {"X-API-Version": "2.0"}
}
```

---

### 5. **Rate Limiting Simulation**

```bash
# Success case
POST /api/generate {
  "prompt": "Successful API call",
  "filename": "success.json",
  "status_code": 200,
  "headers": {
    "X-RateLimit-Limit": "100",
    "X-RateLimit-Remaining": "95",
    "X-RateLimit-Reset": "1700000000"
  }
}

# Rate limited case
POST /api/generate {
  "prompt": "Rate limit exceeded error",
  "filename": "rate-limited.json",
  "status_code": 429,
  "headers": {
    "X-RateLimit-Limit": "100",
    "X-RateLimit-Remaining": "0",
    "Retry-After": "60"
  },
  "delay_ms": 100
}
```

---

## 🔍 Dynamic Routing

The server automatically registers routes for all mock files with their configurations:

```
[Dynamic Routes] Scanning for mock endpoints in: ./mocks
[Dynamic Routes] Registered: GET /mocks/users.json (Status: 200, Delay: 0ms)
[Dynamic Routes] Registered: POST /mocks/create-user.json (Status: 201, Delay: 500ms)
[Dynamic Routes] Registered: DELETE /mocks/delete-user.json (Status: 204, Delay: 0ms)
[Dynamic Routes] Successfully registered 3 mock endpoints
```

---

## 📝 Best Practices

### 1. **Match Real API Behavior**

```json
{
  "method": "POST",
  "status_code": 201,
  "headers": {
    "Location": "/api/users/123",
    "Content-Type": "application/json"
  }
}
```

### 2. **Include Realistic Headers**

```json
{
  "headers": {
    "X-Request-ID": "abc-123",
    "X-Response-Time": "45ms",
    "Cache-Control": "public, max-age=300"
  }
}
```

### 3. **Test Edge Cases**

- Slow networks (2000ms+ delay)
- Error responses (400, 500 series)
- Empty responses (204 No Content)
- Large payloads with delays

### 4. **Document Endpoints**

```json
{
  "description": "Returns paginated list of users. Supports ?page= and ?limit= query params"
}
```

### 5. **Version Your Mocks**

```
mocks/
├── v1/
│   └── users.json (method: GET, headers: {"X-API-Version": "1"})
└── v2/
    └── users.json (method: GET, headers: {"X-API-Version": "2"})
```

---

## 🛠️ Frontend Usage

The frontend now includes configuration fields:

1. **HTTP Method** - Dropdown selector
2. **Status Code** - Number input (100-599)
3. **Delay** - Milliseconds input
4. **Headers** - JSON textarea
5. **Description** - Text input

All fields are optional with sensible defaults:

- Method: `GET`
- Status: `200`
- Delay: `0ms`
- Headers: `{"Content-Type": "application/json"}`

---

## 🔄 Updating Configurations

To update an endpoint's configuration:

1. Delete the existing mock
2. Regenerate with new configuration

Or manually edit the `.config.json` file and restart the server.

---

## 🎯 Summary

The configurable endpoints feature provides:

✅ **Full HTTP method support** (GET, POST, PUT, PATCH, DELETE, OPTIONS, HEAD)
✅ **Custom status codes** (100-599)
✅ **Response headers** (any headers you need)
✅ **Network delay simulation** (milliseconds)
✅ **Endpoint documentation** (descriptions)
✅ **Dynamic routing** (automatic registration)
✅ **RESTful patterns** (proper status codes and methods)

Perfect for building realistic API mocks that match production behavior! 🚀
