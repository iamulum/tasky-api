#!/bin/sh
set -e

# Set up Go environment
export GOPATH=/go
export PATH=$PATH:$GOPATH/bin

# Install dependencies
echo "Installing dependencies..."
cd /app
go mod download

echo "Starting application..."
exec air -c /app/docker/development/air.toml