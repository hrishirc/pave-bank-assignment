#!/bin/bash

# Setup development environment for PAVE Banking Assignment

echo "Setting up development environment for PAVE Banking Assignment..."

# Initialize Go workspace
if command -v go &> /dev/null; then
    echo "Initializing Go workspace..."
    go work sync
    if [ $? -eq 0 ]; then
        echo "✅ Go workspace initialized"
    else
        echo "⚠️  Warning: Could not initialize Go workspace"
    fi
fi

# Check if Temporal CLI is available
if ! command -v temporal &> /dev/null; then
    echo "Error: Temporal CLI is not installed. Please install it first."
    echo "Install from: brew install temporal"
    exit 1
fi

# Start Temporal development server
echo "Starting Temporal development server..."
temporal server start-dev &
TEMPORAL_PID=$!

# Wait for Temporal to be ready
echo "Waiting for Temporal server to be ready..."
sleep 5

# Check if Temporal is running
curl -s http://localhost:8233 > /dev/null
if [ $? -ne 0 ]; then
    echo "Error: Temporal server is not responding. Please check the process."
    kill $TEMPORAL_PID 2>/dev/null
    exit 1
fi

echo "✅ Temporal development server is running (PID: $TEMPORAL_PID)"
echo "📊 Temporal UI available at: http://localhost:8233"
echo "🔗 Temporal gRPC endpoint: localhost:7233"
echo ""
echo "To stop the server later, run: kill $TEMPORAL_PID"

# Check if Encore CLI is available
if ! command -v encore &> /dev/null; then
    echo "Warning: Encore CLI not found in PATH. Make sure it's installed and added to PATH."
    echo "Install from: https://encore.dev/docs/install"
else
    echo "✅ Encore CLI is available"
fi

# Check Go version
if command -v go &> /dev/null; then
    go_version=$(go version | cut -d' ' -f3 | sed 's/go//')
    echo "✅ Go version: $go_version"
else
    echo "Warning: Go is not installed or not in PATH"
fi

echo ""
echo "🎉 Development environment setup complete!"
echo ""
echo "Starting Encore application with embedded Temporal worker..."

# Ensure we clean up the Temporal server when this script exits
trap 'echo "Stopping Temporal dev server (PID: $TEMPORAL_PID)"; kill $TEMPORAL_PID 2>/dev/null' EXIT

# Run Encore in the foreground (blocks)
encore run
