#!/bin/bash

# Initialize database with schema migrations
# Usage: ./scripts/init-database.sh [CONNECTION_NAME]

set -e

CONNECTION_NAME="${1}"

if [ -z "$CONNECTION_NAME" ]; then
    echo "Error: CONNECTION_NAME not provided"
    echo "Usage: ./scripts/init-database.sh PROJECT:REGION:INSTANCE"
    echo "Example: ./scripts/init-database.sh my-project:us-central1:scifipoll-db"
    exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
MIGRATIONS_DIR="${PROJECT_ROOT}/migrations"

echo "Initializing database: ${CONNECTION_NAME}"

# Install cloud-sql-proxy if not available
if ! command -v cloud-sql-proxy &> /dev/null; then
    echo "Installing cloud-sql-proxy..."
    curl -o cloud-sql-proxy https://storage.googleapis.com/cloud-sql-connectors/cloud-sql-proxy/v2.8.0/cloud-sql-proxy.linux.amd64
    chmod +x cloud-sql-proxy
    sudo mv cloud-sql-proxy /usr/local/bin/
fi

# Start cloud-sql-proxy in background
echo "Starting Cloud SQL Proxy..."
cloud-sql-proxy ${CONNECTION_NAME} --port 5432 &
PROXY_PID=$!

# Wait for proxy to be ready
sleep 3

# Run migrations
echo "Running migrations..."
for migration in ${MIGRATIONS_DIR}/*.sql; do
    echo "Applying $(basename $migration)..."
    PGPASSWORD=${DB_PASSWORD:-postgres} psql -h localhost -U ${DB_USER:-scifipoll} -d ${DB_NAME:-scifipoll} -f "$migration"
done

# Stop proxy
echo "Stopping Cloud SQL Proxy..."
kill $PROXY_PID

echo "Database initialized successfully!"
