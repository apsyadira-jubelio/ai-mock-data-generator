# Docker Deployment Guide

This guide covers deploying the AI Mock Data Generator using Docker and Docker Compose.

## 🐳 Quick Start with Docker Compose

### 1. Prerequisites

- Docker Engine 20.10+
- Docker Compose v2.0+

### 2. Setup

```bash
# Clone the repository
git clone <your-repo-url>
cd poc-api-mocking

# Create environment file for API
cp apps/api/.env.example apps/api/.env

# Edit apps/api/.env and add your OpenAI API key
nano apps/api/.env
```

### 3. Run with Docker Compose

```bash
# Build and start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down
```

**Access the application:**

- Frontend: http://localhost:3000
- Backend API: http://localhost:8080
- Backend Health: http://localhost:8080/health

---

## 🔨 Building Individual Images

### Backend API

```bash
cd apps/api

# Build image
docker build -t ai-mocker-api:latest .

# Run container
docker run -d \
  --name ai-mocker-api \
  -p 8080:8080 \
  -e OPENAI_API_KEY=your-api-key-here \
  -v $(pwd)/mocks:/root/mocks \
  ai-mocker-api:latest

# View logs
docker logs -f ai-mocker-api
```

### Frontend Web

```bash
cd apps/web

# Build image
docker build -t ai-mocker-web:latest .

# Run container
docker run -d \
  --name ai-mocker-web \
  -p 3000:80 \
  ai-mocker-web:latest

# View logs
docker logs -f ai-mocker-web
```

---

## 🚀 Production Deployment

### Option 1: Docker Compose (Recommended for VPS)

**On your server:**

```bash
# Pull latest code
git pull origin main

# Build and restart services
docker-compose up -d --build

# Or use production compose file
docker-compose -f docker-compose.prod.yml up -d
```

### Option 2: Container Registry (GHCR)

The CI/CD pipeline automatically builds and pushes images to GitHub Container Registry.

**Pull and run:**

```bash
# Login to GHCR
echo $GITHUB_TOKEN | docker login ghcr.io -u USERNAME --password-stdin

# Pull images
docker pull ghcr.io/your-username/ai-mocker/api:main
docker pull ghcr.io/your-username/ai-mocker/web:main

# Run with compose
docker-compose -f docker-compose.prod.yml up -d
```

---

## 📊 Environment Variables

### Backend (API)

| Variable         | Required | Default | Description         |
| ---------------- | -------- | ------- | ------------------- |
| `OPENAI_API_KEY` | ✅ Yes   | -       | Your OpenAI API key |
| `PORT`           | No       | 8080    | Server port         |

### Frontend (Web)

| Variable       | Required | Default               | Description     |
| -------------- | -------- | --------------------- | --------------- |
| `VITE_API_URL` | No       | http://localhost:8080 | Backend API URL |

**Build-time configuration:**

```bash
# Build with custom API URL
docker build \
  --build-arg VITE_API_URL=https://api.yourdomain.com \
  -t ai-mocker-web:latest \
  ./apps/web
```

---

## 🔍 Health Checks

Both containers include health checks:

```bash
# Check API health
curl http://localhost:8080/health
# Expected: {"status":"ok"}

# Check Web health
curl http://localhost:3000/health
# Expected: healthy
```

---

## 📦 Docker Compose Configuration

### Development (docker-compose.yml)

```yaml
services:
  api:
    build: ./apps/api
    ports: ["8080:8080"]
    volumes: ["./apps/api/mocks:/root/mocks"]

  web:
    build: ./apps/web
    ports: ["3000:80"]
    depends_on: [api]
```

### Production (docker-compose.prod.yml)

Create this file for production:

```yaml
version: "3.8"

services:
  api:
    image: ghcr.io/your-username/ai-mocker/api:main
    restart: always
    environment:
      - PORT=8080
    env_file:
      - ./apps/api/.env
    volumes:
      - mocks-data:/root/mocks
    networks:
      - ai-mocker

  web:
    image: ghcr.io/your-username/ai-mocker/web:main
    restart: always
    ports:
      - "80:80"
    depends_on:
      - api
    networks:
      - ai-mocker

networks:
  ai-mocker:
    driver: bridge

volumes:
  mocks-data:
```

---

## 🔒 Security Best Practices

1. **Use secrets for sensitive data:**

   ```bash
   # Use Docker secrets instead of env vars
   echo "sk-your-key" | docker secret create openai_key -
   ```

2. **Run as non-root user:**

   - Backend already uses Alpine with minimal privileges
   - Frontend runs nginx with standard configuration

3. **Update regularly:**

   ```bash
   # Pull latest images
   docker-compose pull
   docker-compose up -d
   ```

4. **Enable firewall:**
   ```bash
   # Only expose necessary ports
   ufw allow 80/tcp
   ufw allow 443/tcp
   ```

---

## 📝 Volumes

### Backend Mocks Directory

Generated JSON files are stored in a volume:

```bash
# View volume
docker volume ls | grep mocks

# Backup mocks
docker run --rm \
  -v poc-api-mocking_mocks-data:/data \
  -v $(pwd):/backup \
  alpine tar czf /backup/mocks-backup.tar.gz /data

# Restore mocks
docker run --rm \
  -v poc-api-mocking_mocks-data:/data \
  -v $(pwd):/backup \
  alpine tar xzf /backup/mocks-backup.tar.gz -C /
```

---

## 🐛 Troubleshooting

### Container won't start

```bash
# Check logs
docker-compose logs api
docker-compose logs web

# Check container status
docker-compose ps

# Restart services
docker-compose restart
```

### API returns errors

```bash
# Check if API key is set
docker-compose exec api env | grep OPENAI

# Test health endpoint
curl http://localhost:8080/health

# Check mocks directory
docker-compose exec api ls -la /root/mocks
```

### Frontend can't connect to API

```bash
# Check if both containers are on same network
docker network inspect poc-api-mocking_ai-mocker-network

# Test API from web container
docker-compose exec web wget -O- http://api:8080/health

# Check CORS settings in main.go
```

### Out of disk space

```bash
# Clean up unused images and containers
docker system prune -a

# Remove old volumes
docker volume prune
```

---

## 📈 Monitoring

### Using Docker stats

```bash
# Real-time resource usage
docker stats ai-mocker-api ai-mocker-web

# View logs
docker-compose logs -f --tail=100
```

### Log Management

```bash
# Limit log size in docker-compose.yml
services:
  api:
    logging:
      driver: "json-file"
      options:
        max-size: "10m"
        max-file: "3"
```

---

## 🔄 CI/CD Integration

The project includes GitHub Actions workflow that:

1. ✅ Runs tests on push/PR
2. ✅ Builds Docker images
3. ✅ Pushes to GitHub Container Registry
4. ✅ Runs integration tests

**Setup:**

1. Enable GitHub Actions in your repository
2. Add `OPENAI_API_KEY` to repository secrets (for testing)
3. Push to main branch to trigger deployment

---

## 📚 Additional Resources

- [Docker Documentation](https://docs.docker.com/)
- [Docker Compose Documentation](https://docs.docker.com/compose/)
- [GitHub Actions Documentation](https://docs.github.com/en/actions)
- [GHCR Documentation](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry)
