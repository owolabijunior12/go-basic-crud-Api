#!/bin/bash
# Quick Start Script for Go CRUD API
# This script helps you get started quickly

set -e

echo "================================"
echo "Go CRUD API - Quick Start Setup"
echo "================================"
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21 or higher."
    echo "Visit: https://golang.org/dl"
    exit 1
fi

echo "✓ Go is installed: $(go version)"
echo ""

# Create .env file from template if it doesn't exist
if [ ! -f .env ]; then
    echo "📝 Creating .env file from template..."
    if [ -f .env.example ]; then
        cp .env.example .env
        echo "✓ .env file created. Please review and update if needed."
    else
        echo "⚠️  .env.example not found"
    fi
else
    echo "✓ .env file already exists"
fi

echo ""
echo "📦 Downloading dependencies..."
go mod download
go mod tidy

echo "✓ Dependencies downloaded"
echo ""

echo "🔨 Building the application..."
go build -o crud-api .

echo "✓ Build successful!"
echo ""

echo "================================"
echo "Setup Complete!"
echo "================================"
echo ""
echo "To start the server, run:"
echo "  ./crud-api"
echo ""
echo "Or on Windows:"
echo "  crud-api.exe"
echo ""
echo "The API will be available at: http://localhost:8080"
echo ""
echo "📖 Documentation:"
echo "  - README.md       - Overview and learning guide"
echo "  - TESTING.md      - API endpoints and examples"
echo "  - DEPLOYMENT.md   - Production deployment guide"
echo ""
echo "🔗 Quick Links:"
echo "  - Health check: http://localhost:8080/health"
echo "  - API docs: See TESTING.md for curl examples"
echo ""
