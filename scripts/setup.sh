#!/bin/bash

# Panic Button Backend Setup Script

echo "🚀 Setting up Panic Button Backend..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21+ from https://golang.org/dl/"
    exit 1
fi

# Check Go version
GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
echo "✅ Go version: $GO_VERSION"

# Initialize Go module if not exists
if [ ! -f "go.mod" ]; then
    echo "📦 Initializing Go module..."
    go mod init github.com/vinniharu/panic-button-backend
fi

# Install dependencies
echo "📦 Installing dependencies..."
go mod tidy

# Check if .env file exists
if [ ! -f ".env" ]; then
    echo "⚙️ Creating .env file from template..."
    cp env.example .env
    echo "📝 Please edit .env file with your Supabase credentials"
fi

# Check if database is configured
if grep -q "your_database_password" .env; then
    echo "⚠️  Please update your database credentials in .env file"
    echo "   - Set DB_HOST to your Supabase database host"
    echo "   - Set DB_PASSWORD to your Supabase database password"
    echo "   - Set JWT_SECRET to a secure random string"
fi

echo ""
echo "🎉 Setup complete!"
echo ""
echo "Next steps:"
echo "1. Edit .env file with your Supabase credentials"
echo "2. Run database migrations: go run cmd/migrate/main.go"
echo "3. Start the server: go run main.go"
echo ""
echo "The server will be available at http://localhost:8080"
