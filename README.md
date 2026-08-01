# TaskFlow Pro

A production-quality **Project Management System** backend built with Go — demonstrating clean architecture, multi-tenancy, RBAC, JWT authentication, Redis caching, and scalable API design.

> Built as a portfolio project to showcase Go backend engineering skills.

---

## Tech Stack

| Layer | Technology |
|---|---|
| Language | Go 1.24+ |
| HTTP Router | Chi v5 |
| Database | PostgreSQL 16 |
| ORM | GORM v2 |
| Cache / Rate Limiting | Redis 7 |
| Authentication | JWT (HS256) + Refresh Token Rotation |
| Logging | zerolog (structured JSON) |
| Containerization | Docker + Docker Compose |
| CI | GitHub Actions |

---

## Architecture

```
cmd/api/main.go          ← Entry point & dependency injection
internal/
  config/                ← Environment configuration
  domain/                ← Pure business entities (no DB tags)
  dto/                   ← Request/response shapes
  repository/            ← Data access interfaces + Postgres implementations
  service/               ← All business logic
  handler/               ← Thin HTTP handlers
  middleware/            ← Auth, RBAC, rate limiting, logging, CORS
  router/                ← Route registration
  server/                ← Graceful shutdown
  pkg/                   ← Reusable utilities (token, validator, pagination, etc.)
```

**Key Patterns:** Clean Architecture · Repository Pattern · Dependency Injection · Cache-Aside · State Machine (task status) · Refresh Token Rotation · Multi-tenancy

---

## Quick Start

### Prerequisites
- Go 1.24+
- Docker & Docker Compose

### 1. Clone and configure
```bash
git clone https://github.com/Arozaa/taskflow-pro
cd taskflow-pro
cp .env.example .env
# Edit .env with your settings
```

### 2. Start services
```bash
docker-compose up -d
```

### 3. Run the API locally
```bash
make run
```

The API is available at `http://localhost:8080`

---

## API Quick Reference

### Auth
```
POST /api/v1/auth/register    Register new user
POST /api/v1/auth/login       Login → returns access + refresh tokens
POST /api/v1/auth/refresh     Rotate refresh token
POST /api/v1/auth/logout      Revoke tokens
GET  /api/v1/auth/me          Get own profile
PATCH /api/v1/auth/me         Update profile
```

### Workspaces
```
POST   /api/v1/workspaces
GET    /api/v1/workspaces
GET    /api/v1/workspaces/:slug
PATCH  /api/v1/workspaces/:slug
DELETE /api/v1/workspaces/:slug
```

### Projects & Tasks
```
POST/GET  /api/v1/workspaces/:slug/projects
POST/GET  /api/v1/workspaces/:slug/projects/:id/tasks
POST      /api/v1/workspaces/:slug/tasks/:id/move   ← state machine
POST      /api/v1/workspaces/:slug/tasks/:id/assign
POST/GET  /api/v1/workspaces/:slug/tasks/:id/comments
POST/GET  /api/v1/workspaces/:slug/tasks/:id/time-logs
```

---

## Authentication Flow

```
1. POST /auth/register or /auth/login
   → Returns: { access_token, refresh_token, ... }

2. All protected requests:
   → Header: Authorization: Bearer <access_token>

3. When access_token expires (15 min):
   → POST /auth/refresh  { refresh_token }
   → Returns new token pair (rotation — old refresh token invalidated)

4. Logout:
   → POST /auth/logout  { refresh_token }
   → Refresh token revoked in DB, access token JTI blacklisted in Redis
```

---

## Role-Based Access Control

| Role | Scope | Permissions |
|---|---|---|
| `admin` | Platform | Full access to all resources |
| `user` | Platform | Own workspaces and memberships |
| `owner` | Workspace | Full workspace control |
| `admin` | Workspace | Manage members and projects |
| `member` | Workspace | Create and manage projects |
| `viewer` | Workspace | Read-only access |
| `manager` | Project | Full project control |
| `contributor` | Project | Create and edit tasks |
| `viewer` | Project | Read-only access |

---

## Development Commands

```bash
make run              # Run API locally
make test             # Run unit tests with race detector
make test-integration # Run integration tests (needs Docker)
make build            # Compile binary to ./bin/
make docker-up        # Start all services
make docker-down      # Stop all services
make lint             # Run golangci-lint
make fmt              # Format code
make swag             # Regenerate Swagger docs
make seed             # Seed database with sample data
```

---

## Project Highlights

- **Zero panic in production** — Recoverer middleware + graceful shutdown
- **No N+1 queries** — JOIN-based member fetching, explicit query building
- **Rate limiting** — Redis sliding window, per-user and per-IP
- **Audit trail** — Every create/update/delete logged to `activity_logs` with JSONB diffs
- **State machine** — Task status transitions enforced in service layer
- **Cache-aside** — Workspace and user profiles cached in Redis with invalidation
- **Test coverage** — Unit tests for all business logic, integration tests for HTTP stack

---

## Deployment

See [DEPLOYMENT.md](docs/DEPLOYMENT.md) for Railway/Render deployment guide.
