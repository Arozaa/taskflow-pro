# Deployment Guide

## Option A: Railway (Recommended — free tier available)

### 1. Push to GitHub
```bash
git init
git add .
git commit -m "feat: initial taskflow-pro implementation"
git remote add origin https://github.com/Arozaa/taskflow-pro
git push -u origin main
```

### 2. Create Railway project
1. Go to [railway.app](https://railway.app) → New Project → Deploy from GitHub
2. Select your `taskflow-pro` repository
3. Railway auto-detects Go and uses the Dockerfile

### 3. Add services
In your Railway project, add:
- **PostgreSQL** plugin → Railway provisions and injects `DATABASE_URL`
- **Redis** plugin → Railway provisions and injects `REDIS_URL`

### 4. Set environment variables
In Railway → Variables, add all variables from `.env.example`:
```
APP_ENV=production
JWT_SECRET=<generate with: openssl rand -hex 32>
JWT_ACCESS_TOKEN_TTL=15m
JWT_REFRESH_TOKEN_TTL=168h
LOG_LEVEL=info
LOG_FORMAT=json
CORS_ALLOWED_ORIGINS=https://yourfrontend.com
```

Railway auto-sets `DB_HOST`, `DB_PORT`, etc. from the PostgreSQL plugin.

### 5. Run migrations
In Railway → Settings → Deploy → Add a pre-deploy command:
```
migrate -path /app/internal/database/migrations -database "$DATABASE_URL" up
```

---

## Option B: Render

### 1. Create Web Service
- Go to [render.com](https://render.com) → New → Web Service
- Connect GitHub repo
- Build Command: `go build -o taskflow ./cmd/api`
- Start Command: `./taskflow`

### 2. Add managed databases
- New → PostgreSQL (free tier: 256MB)
- New → Redis (free tier)
- Copy the connection strings to environment variables

### 3. Environment variables
Same as Railway — add all variables from `.env.example` in Render dashboard.

---

## Docker Production Deployment

```bash
# Build production image
docker build -t taskflow-pro:latest .

# Push to registry
docker tag taskflow-pro:latest ghcr.io/Arozaa/taskflow-pro:latest
docker push ghcr.io/Arozaa/taskflow-pro:latest

# Deploy with docker-compose on VPS
docker-compose -f docker-compose.yml up -d
```

---

## Health Checks

- Liveness: `GET /health` → 200 if process is running
- Readiness: `GET /readyz` → 200 only if PostgreSQL + Redis are reachable

Configure your load balancer to use `/readyz` as the health check endpoint.
