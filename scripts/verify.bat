@echo off
REM Panic Button Backend Verification Script

echo 🔍 Verifying Panic Button Backend...

REM Check if Go is installed
go version >nul 2>&1
if %errorlevel% neq 0 (
    echo ❌ Go is not installed
    exit /b 1
)

echo ✅ Go is installed
go version

REM Check if .env file exists
if not exist ".env" (
    echo ⚠️  .env file not found. Copy from env.example
    echo    copy env.example .env
    echo    Then edit .env with your Supabase credentials
)

REM Install dependencies
echo 📦 Installing dependencies...
go mod tidy

REM Build the application
echo 🔨 Building application...
go build -o bin/server main.go
if %errorlevel% neq 0 (
    echo ❌ Main application build failed
    exit /b 1
)
echo ✅ Main application builds successfully

REM Build the migration tool
echo 🔨 Building migration tool...
go build -o bin/migrate cmd/migrate/main.go
if %errorlevel% neq 0 (
    echo ❌ Migration tool build failed
    exit /b 1
)
echo ✅ Migration tool builds successfully

REM Run tests
echo 🧪 Running tests...
go test ./...
if %errorlevel% neq 0 (
    echo ❌ Some tests failed
    exit /b 1
)
echo ✅ All tests pass

REM Check for linting issues
echo 🔍 Checking for linting issues...
go vet ./...
if %errorlevel% neq 0 (
    echo ⚠️  Some linting issues found
) else (
    echo ✅ No linting issues found
)

echo.
echo 🎉 Verification complete!
echo.
echo Next steps:
echo 1. Configure .env file with your Supabase credentials
echo 2. Run database migrations: go run cmd/migrate/main.go
echo 3. Start the server: go run main.go
echo.
echo Server will be available at http://localhost:8080
