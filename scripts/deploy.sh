#!/bin/bash

# Deploy infrastructure with OpenTofu
# Usage: ./scripts/deploy.sh [environment]

set -e

ENVIRONMENT="${1:-dev}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
INFRA_DIR="${PROJECT_ROOT}/infrastructure"

echo "Deploying infrastructure for environment: ${ENVIRONMENT}"

cd "${INFRA_DIR}"

# Initialize Tofu if not already done
if [ ! -d ".terraform" ]; then
    echo "Initializing OpenTofu..."
    tofu init
fi

# Validate configuration
echo "Validating configuration..."
tofu validate

# Plan changes
echo "Planning changes..."
tofu plan -out=tfplan

# Apply changes
echo "Applying changes..."
read -p "Do you want to apply these changes? (yes/no): " confirm
if [ "$confirm" == "yes" ]; then
    tofu apply tfplan
    rm tfplan

    echo ""
    echo "Deployment complete!"
    echo ""
    echo "Getting service URLs..."
    tofu output
else
    echo "Deployment cancelled"
    rm tfplan
    exit 1
fi
