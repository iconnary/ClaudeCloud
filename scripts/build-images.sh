#!/bin/bash

# Build and push Docker images to Google Container Registry
# Usage: ./scripts/build-images.sh [PROJECT_ID]

set -e

PROJECT_ID="${1:-${GCP_PROJECT_ID}}"

if [ -z "$PROJECT_ID" ]; then
    echo "Error: PROJECT_ID not provided"
    echo "Usage: ./scripts/build-images.sh PROJECT_ID"
    echo "Or set GCP_PROJECT_ID environment variable"
    exit 1
fi

echo "Building images for project: $PROJECT_ID"

# Build backend image
echo "Building backend image..."
gcloud builds submit ./backend \
    --tag gcr.io/${PROJECT_ID}/scifipoll-backend:latest \
    --project ${PROJECT_ID}

# Build frontend image
echo "Building frontend image..."
gcloud builds submit ./frontend \
    --tag gcr.io/${PROJECT_ID}/scifipoll-frontend:latest \
    --project ${PROJECT_ID}

echo "Images built successfully!"
echo "Backend: gcr.io/${PROJECT_ID}/scifipoll-backend:latest"
echo "Frontend: gcr.io/${PROJECT_ID}/scifipoll-frontend:latest"
