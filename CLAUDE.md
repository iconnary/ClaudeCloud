# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

SciFi Poll is a production-ready, full-stack cloud-native voting application deployed on Google Cloud Platform. The architecture follows modern cloud-native patterns with:

- **Frontend**: React + TypeScript (Vite) served via Nginx on Cloud Run
- **Backend**: Go REST API on Cloud Run with gorilla/mux router
- **Database**: PostgreSQL 15 on CloudSQL (private IP only)
- **Infrastructure**: OpenTofu/Terraform for IaC
- **Networking**: VPC with Serverless VPC Access Connector for secure database access

## Development Commands

### Frontend (React + TypeScript + Vite)
```bash
cd frontend
npm install           # Install dependencies
npm run dev          # Start dev server (localhost:3000)
npm run build        # Build for production (TypeScript compile + Vite build)
npm run preview      # Preview production build
```

### Backend (Go)
```bash
cd backend
go mod download      # Install dependencies
go run cmd/server/main.go  # Run server (localhost:8080)

# Set required environment variables first:
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=scifipoll
export DB_PASSWORD=postgres
export DB_NAME=scifipoll
export DB_SSLMODE=disable
export ALLOWED_ORIGINS=http://localhost:3000
```

### Infrastructure (OpenTofu)
```bash
cd infrastructure
tofu init            # Initialize Tofu
tofu validate        # Validate configuration
tofu plan            # Show planned changes
tofu apply           # Apply changes
tofu output          # Show outputs (URLs, connection names)
```

### Database Migrations
```bash
# Via Cloud SQL Proxy
cloud-sql-proxy PROJECT:REGION:INSTANCE --port 5432
psql -h localhost -U scifipoll -d scifipoll -f migrations/001_initial_schema.sql

# Or use the script
./scripts/init-database.sh CONNECTION_NAME
```

### Build and Deploy
```bash
# Build both container images
./scripts/build-images.sh YOUR_PROJECT_ID

# Deploy full infrastructure
./scripts/deploy.sh

# Local development with Docker Compose
./scripts/local-dev.sh  # Starts PostgreSQL, backend, and frontend
```

## Architecture Patterns

### Backend Structure (Go)
The backend follows Go project layout conventions:
- `cmd/server/main.go` - Application entry point, sets up router, middleware, and server
- `internal/database/` - Database layer with connection pooling and query methods
  - `db.go` - Connection management, reads config from environment variables
  - `votes.go` - Vote recording and retrieval queries
- `internal/handlers/` - HTTP handlers with dependency injection pattern
  - `handlers.go` - All route handlers (GetVotes, PostVote, Health)
- `internal/models/` - Data models and request/response types

**Key patterns:**
- Dependency injection: Handler struct holds DB connection
- Environment-based configuration via `NewDBFromEnv()`
- Connection pooling: 25 max open, 5 max idle, 5min lifetime
- Context-aware database operations with timeouts
- CORS configured via `ALLOWED_ORIGINS` env var (defaults to `*` for dev)

### Frontend Structure (React)
- `src/App.tsx` - Main application component with voting logic
- `src/components/` - Reusable React components (VoteButton, VoteResults)
- `src/services/api.ts` - Axios-based API client
- `src/types/` - TypeScript type definitions
- Uses Vite for fast builds and HMR
- API URL configured via `VITE_API_URL` environment variable

### Database Design
- `votes` table: Individual vote records with metadata (IP, user agent, timestamp)
- `vote_counts` table: Aggregated counts for performance
- PostgreSQL trigger (`update_vote_count()`) automatically updates counts on insert
- Indexes on `voted_at` and `franchise` for query optimization

### Infrastructure (OpenTofu)
Files are organized by service:
- `main.tf` - Provider config and API enablement
- `cloudrun.tf` - Both frontend and backend Cloud Run services
- `cloudsql.tf` - PostgreSQL instance configuration
- `network.tf` - VPC, subnet, and Serverless VPC Access Connector
- `secrets.tf` - Secret Manager for database password
- `variables.tf` - Input variables (project_id, region, environment)
- `outputs.tf` - Service URLs and connection names

**Key infrastructure patterns:**
- Backend uses VPC connector for private CloudSQL access
- Frontend has no VPC access (public-only)
- Database uses private IP only, no public exposure
- Secrets stored in Secret Manager, not environment variables directly
- Auto-scaling: 0-10 instances (scales to zero when idle)

## Important Notes

### Database Connections
- In GCP: Backend connects to CloudSQL via Unix socket `/cloudsql/PROJECT:REGION:INSTANCE`
- Backend must have VPC connector attached to reach private CloudSQL IP
- Connection string format: `host=/cloudsql/INSTANCE_CONNECTION_NAME`
- SSL mode is `require` in production, `disable` for local dev

### CORS Configuration
Backend CORS is controlled by `ALLOWED_ORIGINS` environment variable. For production, set this to the exact frontend URL. For development, it defaults to `*`.

### Environment Variables
**Backend requires:**
- `DB_HOST` - Database host (or Unix socket path for Cloud Run)
- `DB_PORT` - Database port (5432)
- `DB_USER` - Database user
- `DB_PASSWORD` - Database password
- `DB_NAME` - Database name
- `DB_SSLMODE` - SSL mode (require/disable)
- `PORT` - Server port (default 8080, Cloud Run sets this)
- `ALLOWED_ORIGINS` - CORS allowed origins

**Frontend requires:**
- `VITE_API_URL` - Backend API base URL

### Testing
This project currently has no automated tests. When adding tests:
- Backend: Use Go's testing package (`go test ./...`)
- Frontend: Use Vitest (already in devDependencies via Vite)

### Container Builds
Both Dockerfiles use multi-stage builds:
- **Backend**: Build with `golang:1.21` → Run with `alpine`
- **Frontend**: Build with `node:18` → Serve with `nginx:alpine`

Build script tags images as `gcr.io/PROJECT_ID/SERVICE_NAME:latest` and pushes to Google Container Registry.

## Common Development Workflows

### Adding a New API Endpoint
1. Add handler method in `backend/internal/handlers/handlers.go`
2. Add route in `backend/cmd/server/main.go`
3. Add database method in `backend/internal/database/` if needed
4. Add model types in `backend/internal/models/` if needed
5. Update frontend API client in `frontend/src/services/api.ts`

### Modifying Database Schema
1. Create new migration file in `migrations/` (numbered sequentially)
2. Apply migration via `init-database.sh` or manually with psql
3. Update `internal/database/` query methods if schema changes affect queries
4. Update `internal/models/` if data structures change

### Deploying Changes
1. Make code changes
2. Build new container images: `./scripts/build-images.sh PROJECT_ID`
3. Deploy infrastructure: `./scripts/deploy.sh` (Tofu will detect image changes)
4. Verify deployment via Cloud Run logs: `gcloud run services logs read SERVICE_NAME`

## Repository Information

- Main branch: `claude/create-gcp-cloudrun-app-01SSDS8rUReX7KhVZ5abnAQe`
- Module path: `github.com/iconnary/claudecloud/backend`
- Go version: 1.21+
- Node version: 18+
- Region: us-central1 (default, configurable)
