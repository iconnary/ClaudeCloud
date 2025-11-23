# SciFi Poll - Cloud-Native Voting Application

A production-ready, full-stack voting application for choosing between Star Wars and Star Trek. Built with React, Go, PostgreSQL, and deployed on Google Cloud Run.

## Architecture

```
┌─────────────┐      ┌─────────────┐      ┌──────────────┐
│   Frontend  │─────▶│   Backend   │─────▶│   CloudSQL   │
│  (React)    │      │    (Go)     │      │ (PostgreSQL) │
│  Cloud Run  │      │  Cloud Run  │      │  Private IP  │
└─────────────┘      └─────────────┘      └──────────────┘
                            │
                            ▼
                     ┌──────────────┐
                     │     VPC      │
                     │  Connector   │
                     └──────────────┘
```

## Features

### Frontend (React + TypeScript)
- Real-time vote counting with auto-refresh
- Responsive design with gradient UI
- Vote confirmation feedback
- Progress bars with percentage display

### Backend (Go)
- RESTful API with proper error handling
- PostgreSQL database with connection pooling
- CORS configuration for cross-origin requests
- Health check endpoint for monitoring

### Infrastructure (OpenTofu)
- VPC network with private CloudSQL access
- Serverless VPC connector for Cloud Run
- Secret Manager for secure credential storage
- Auto-scaling Cloud Run services (0-10 instances)
- Comprehensive IAM configuration

### Database
- PostgreSQL 15 with SSL
- Automated vote counting with triggers
- IP address and user agent tracking
- Point-in-time recovery support

## Project Structure

```
.
├── frontend/                 # React TypeScript application
│   ├── src/
│   │   ├── components/      # React components
│   │   ├── services/        # API client
│   │   ├── types/           # TypeScript types
│   │   ├── App.tsx          # Main application
│   │   └── main.tsx         # Entry point
│   ├── Dockerfile           # Multi-stage build
│   ├── nginx.conf           # Nginx configuration
│   └── package.json         # Dependencies
│
├── backend/                  # Go REST API
│   ├── cmd/server/          # Application entry point
│   ├── internal/
│   │   ├── database/        # Database layer
│   │   ├── handlers/        # HTTP handlers
│   │   └── models/          # Data models
│   ├── Dockerfile           # Multi-stage build
│   └── go.mod               # Go modules
│
├── infrastructure/          # OpenTofu configurations
│   ├── main.tf             # Main config
│   ├── variables.tf        # Input variables
│   ├── outputs.tf          # Output values
│   ├── cloudsql.tf         # Database config
│   ├── cloudrun.tf         # Service config
│   ├── network.tf          # VPC config
│   └── secrets.tf          # Secret Manager
│
├── migrations/              # Database migrations
│   └── 001_initial_schema.sql
│
└── scripts/                 # Deployment scripts
    ├── build-images.sh     # Build containers
    ├── deploy.sh           # Deploy infrastructure
    ├── init-database.sh    # Initialize database
    └── local-dev.sh        # Local development

```

## Prerequisites

- **Google Cloud Platform Account** with billing enabled
- **gcloud CLI** installed and configured
- **OpenTofu** (or Terraform) installed
- **Docker** for local development
- **Go 1.21+** (for backend development)
- **Node.js 18+** (for frontend development)

## Quick Start

### 1. Clone the Repository

```bash
git clone https://github.com/iconnary/ClaudeCloud.git
cd ClaudeCloud
```

### 2. Configure GCP Project

```bash
export GCP_PROJECT_ID="your-project-id"
gcloud config set project $GCP_PROJECT_ID
```

### 3. Build Container Images

```bash
./scripts/build-images.sh $GCP_PROJECT_ID
```

### 4. Configure Infrastructure

```bash
cd infrastructure
cp terraform.tfvars.example terraform.tfvars
# Edit terraform.tfvars with your values
```

### 5. Deploy Infrastructure

```bash
./scripts/deploy.sh
```

### 6. Initialize Database

```bash
# Get the connection name from Tofu outputs
CONNECTION_NAME=$(cd infrastructure && tofu output -raw database_connection_name)

# Run migrations
./scripts/init-database.sh $CONNECTION_NAME
```

### 7. Access Your Application

```bash
# Get the frontend URL
cd infrastructure
tofu output frontend_url
```

## Local Development

### Using Docker Compose

```bash
./scripts/local-dev.sh
```

This starts:
- PostgreSQL on `localhost:5432`
- Backend API on `localhost:8080`
- Frontend on `localhost:3000`

### Backend Development

```bash
cd backend

# Install dependencies
go mod download

# Set environment variables
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=scifipoll
export DB_PASSWORD=postgres
export DB_NAME=scifipoll
export DB_SSLMODE=disable

# Run the server
go run cmd/server/main.go
```

### Frontend Development

```bash
cd frontend

# Install dependencies
npm install

# Start development server
npm run dev
```

## API Documentation

### GET /api/votes

Get current vote counts.

**Response:**
```json
{
  "star_wars": 42,
  "star_trek": 38
}
```

### POST /api/vote

Submit a vote.

**Request:**
```json
{
  "franchise": "star_wars"
}
```

**Response:**
```json
{
  "star_wars": 43,
  "star_trek": 38
}
```

### GET /health

Health check endpoint.

**Response:**
```json
{
  "status": "healthy",
  "database": "connected"
}
```

## Infrastructure Details

### Cloud Run Services

**Backend:**
- CPU: 1 vCPU
- Memory: 512 Mi
- Concurrency: 80
- Auto-scaling: 0-10 instances
- VPC egress: Private ranges only

**Frontend:**
- CPU: 1 vCPU
- Memory: 256 Mi
- Concurrency: 80
- Auto-scaling: 0-10 instances

### CloudSQL

- **Type:** PostgreSQL 15
- **Tier:** db-f1-micro (upgradable)
- **Disk:** 10GB SSD
- **Availability:** Zonal (single zone)
- **Backups:** Daily at 3 AM UTC
- **SSL:** Required
- **Access:** Private IP only

### Network Configuration

- **VPC:** Custom VPC with /24 subnet
- **Private IP Range:** /16 for VPC peering
- **VPC Connector:** /28 subnet for Cloud Run
- **SSL/TLS:** Required for all connections

## Security Features

- **No Public Database Access:** CloudSQL uses private IP only
- **Secret Management:** Passwords stored in Secret Manager
- **Service Accounts:** Dedicated accounts with minimal permissions
- **SSL/TLS:** Required for database connections
- **CORS:** Configured origin restrictions
- **Security Headers:** X-Frame-Options, X-Content-Type-Options, etc.

## Monitoring & Operations

### View Logs

```bash
# Backend logs
gcloud run services logs read scifipoll-backend --region us-central1

# Frontend logs
gcloud run services logs read scifipoll-frontend --region us-central1

# Database logs
gcloud sql operations list --instance scifipoll-db-dev
```

### Monitor Performance

```bash
# Cloud Run metrics
gcloud run services describe scifipoll-backend --region us-central1

# Database metrics
gcloud sql instances describe scifipoll-db-dev
```

### Database Access

```bash
# Connect via Cloud SQL Proxy
cloud-sql-proxy PROJECT:REGION:INSTANCE --port 5432

# In another terminal
psql -h localhost -U scifipoll -d scifipoll
```

## Cost Estimation

**Typical monthly costs for low-traffic:**
- Cloud Run (both services): ~$5-10
- CloudSQL (db-f1-micro): ~$7-10
- VPC Connector: ~$8
- Networking: ~$1-5

**Total:** ~$21-33/month

**Optimization:**
- Scales to zero when idle
- Use committed use discounts
- Consider sustained use discounts
- Monitor with Cloud Billing budgets

## Troubleshooting

### Backend Can't Connect to Database

```bash
# Check VPC connector
gcloud compute networks vpc-access connectors describe scifipoll-connector --region us-central1

# Verify database is accessible
gcloud sql instances describe scifipoll-db-dev
```

### CORS Errors

Update backend `ALLOWED_ORIGINS` environment variable in `infrastructure/cloudrun.tf`.

### Migration Failures

```bash
# Check database logs
gcloud sql operations list --instance scifipoll-db-dev --limit 10

# Manually connect and check schema
cloud-sql-proxy PROJECT:REGION:INSTANCE
psql -h localhost -U scifipoll -d scifipoll -c "\dt"
```

## CI/CD Integration

### GitHub Actions Example

```yaml
name: Deploy
on:
  push:
    branches: [main]

jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: google-github-actions/setup-gcloud@v1
      - run: ./scripts/build-images.sh ${{ secrets.GCP_PROJECT_ID }}
      - run: cd infrastructure && tofu apply -auto-approve
```

## Environment Variables

### Backend

- `DB_HOST` - Database host
- `DB_PORT` - Database port (default: 5432)
- `DB_USER` - Database user
- `DB_PASSWORD` - Database password
- `DB_NAME` - Database name
- `DB_SSLMODE` - SSL mode (require, disable)
- `PORT` - Server port (default: 8080)
- `ALLOWED_ORIGINS` - CORS allowed origins

### Frontend

- `VITE_API_URL` - Backend API URL

## Development Roadmap

- [ ] Add user authentication
- [ ] Implement rate limiting
- [ ] Add vote analytics dashboard
- [ ] Support for multiple polls
- [ ] Real-time updates with WebSockets
- [ ] Email notifications
- [ ] Custom themes

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

## License

MIT

## Support

For issues and questions:
- Open an issue on GitHub
- Check existing documentation
- Review GCP logs for errors

## Acknowledgments

Built with:
- [React](https://react.dev/)
- [Go](https://go.dev/)
- [PostgreSQL](https://www.postgresql.org/)
- [Google Cloud Run](https://cloud.google.com/run)
- [OpenTofu](https://opentofu.org/)
