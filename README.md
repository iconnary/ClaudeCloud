# ClaudeCloud - Simple GCP Cloud Run Application

A simple Python Flask application designed to run on Google Cloud Run.

## Features

- Simple REST API with multiple endpoints
- Health check endpoint for monitoring
- Echo endpoint for testing POST requests
- Containerized with Docker
- Ready for Cloud Run deployment
- Auto-scaling configuration

## API Endpoints

### GET /
Returns a welcome message
```json
{
  "message": "Hello from Cloud Run!",
  "status": "success",
  "service": "ClaudeCloud"
}
```

### GET /health
Health check endpoint
```json
{
  "status": "healthy",
  "service": "ClaudeCloud"
}
```

### POST /echo
Echoes back the posted JSON data
```bash
curl -X POST https://your-service-url/echo \
  -H "Content-Type: application/json" \
  -d '{"message": "Hello"}'
```

## Local Development

### Prerequisites
- Python 3.11+
- Docker (optional, for container testing)

### Run Locally

1. Install dependencies:
```bash
pip install -r requirements.txt
```

2. Run the application:
```bash
python app.py
```

The application will start on `http://localhost:8080`

### Test with Docker

1. Build the image:
```bash
docker build -t claudecloud .
```

2. Run the container:
```bash
docker run -p 8080:8080 -e PORT=8080 claudecloud
```

## Deployment to Google Cloud Run

### Prerequisites
- Google Cloud SDK installed and configured
- A GCP project with billing enabled
- Cloud Run API enabled
- Cloud Build API enabled

### Enable Required APIs

```bash
gcloud services enable run.googleapis.com
gcloud services enable cloudbuild.googleapis.com
```

### Quick Deploy

1. Set your project ID:
```bash
export GCP_PROJECT_ID=your-project-id
```

2. Run the deployment script:
```bash
./deploy.sh
```

### Manual Deployment

1. Build and push the container:
```bash
gcloud builds submit --tag gcr.io/YOUR_PROJECT_ID/claudecloud
```

2. Deploy to Cloud Run:
```bash
gcloud run deploy claudecloud \
  --image gcr.io/YOUR_PROJECT_ID/claudecloud \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated
```

### Deploy with Configuration File

Update `cloudrun.yaml` with your project ID, then:
```bash
gcloud run services replace cloudrun.yaml --region us-central1
```

## Configuration

### Environment Variables
- `PORT`: Port number (automatically set by Cloud Run, defaults to 8080)

### Resource Limits
- CPU: 1 vCPU
- Memory: 512 Mi
- Max instances: 10
- Min instances: 0 (scales to zero)

## Project Structure

```
.
├── app.py              # Flask application
├── requirements.txt    # Python dependencies
├── Dockerfile         # Container definition
├── .dockerignore      # Files to exclude from image
├── deploy.sh          # Deployment script
├── cloudrun.yaml      # Cloud Run service configuration
└── README.md          # This file
```

## Testing

Test the deployed service:

```bash
# Get the service URL
SERVICE_URL=$(gcloud run services describe claudecloud \
  --platform managed \
  --region us-central1 \
  --format 'value(status.url)')

# Test the endpoints
curl $SERVICE_URL
curl $SERVICE_URL/health
curl -X POST $SERVICE_URL/echo \
  -H "Content-Type: application/json" \
  -d '{"test": "data"}'
```

## Monitoring

View logs:
```bash
gcloud run services logs read claudecloud --region us-central1
```

## Cost Optimization

Cloud Run charges based on:
- Request count
- Compute time
- Memory usage
- Egress traffic

This application is configured to scale to zero when not in use, minimizing costs.

## License

MIT
