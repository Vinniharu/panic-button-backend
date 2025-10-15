#!/bin/bash

# Panic Button Backend Verification Script

echo "🔍 Verifying Panic Button Backend..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed"
    exit 1
fi

echo "✅ Go is installed: $(go version)"

# Check if .env file exists
if [ ! -f ".env" ]; then
    echo "⚠️  .env file not found. Copy from env.example"
    echo "   cp env.example .env"
    echo "   Then edit .env with your Supabase credentials"
fi

# Install dependencies
echo "📦 Installing dependencies..."
go mod tidy

# Build the application
echo "🔨 Building application..."
if go build -o bin/server main.go; then
    echo "✅ Main application builds successfully"
else
    echo "❌ Main application build failed"
    exit 1
fi

# Build the migration tool
echo "🔨 Building migration tool..."
if go build -o bin/migrate cmd/migrate/main.go; then
    echo "✅ Migration tool builds successfully"
else
    echo "❌ Migration tool build failed"
    exit 1
fi

# Run tests
echo "🧪 Running tests..."
if go test ./...; then
    echo "✅ All tests pass"
else
    echo "❌ Some tests failed"
    exit 1
fi

# Check for linting issues
echo "🔍 Checking for linting issues..."
if go vet ./...; then
    echo "✅ No linting issues found"
else
    echo "⚠️  Some linting issues found"
fi

echo ""
echo "🎉 Verification complete!"
echo ""
echo "Next steps:"
echo "1. Configure .env file with your Supabase credentials"
echo "2. Run database migrations: go run cmd/migrate/main.go"
echo "3. Start the server: go run main.go"
echo ""
echo "Server will be available at http://localhost:8080"
