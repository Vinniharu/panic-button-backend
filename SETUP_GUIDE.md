# Panic Button Backend - Setup Guide

## 🚀 Quick Start

### 1. Prerequisites
- Go 1.21 or higher
- Supabase account
- Git

### 2. Installation

```bash
# Clone the repository
git clone https://github.com/vinniharu/panic-button-backend.git
cd panic-button-backend

# Run setup script (Linux/Mac)
chmod +x scripts/setup.sh
./scripts/setup.sh

# Or manually:
cp env.example .env
go mod tidy
```

### 3. Database Setup

1. **Create Supabase Project**
   - Go to [Supabase Dashboard](https://supabase.com/dashboard)
   - Create a new project
   - Note your database credentials

2. **Configure Environment**
   ```bash
   # Edit .env file with your credentials
   DB_HOST=db.xxxxxxxxxx.supabase.co
   DB_PASSWORD=your_secure_password
   JWT_SECRET=$(openssl rand -base64 32)
   ```

3. **Run Migrations**
   ```bash
   go run cmd/migrate/main.go
   ```

### 4. Start the Server

```bash
# Development
go run main.go

# Or with hot reload (install air first)
go install github.com/cosmtrek/air@latest
air

# Or use Makefile
make run
```

## 📚 API Usage Examples

### Register User
```bash
curl -X POST http://localhost:8080/api/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "+1234567890",
    "password": "securePassword123"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/users/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "securePassword123"
  }'
```

### Trigger Panic Alert
```bash
curl -X POST http://localhost:8080/api/panic/trigger \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "user_id": "uuid-here",
    "location": {
      "latitude": 40.7128,
      "longitude": -74.0060,
      "accuracy": 10.5,
      "timestamp": "2025-01-15T10:30:00Z"
    }
  }'
```

### WebSocket Connection
```javascript
const ws = new WebSocket('ws://localhost:8080/ws/monitor');

ws.onmessage = function(event) {
  const data = JSON.parse(event.data);
  console.log('Received:', data);
};
```

## 🔧 Development Commands

```bash
# Install dependencies
make deps

# Run tests
make test

# Format code
make fmt

# Build application
make build

# Run migrations
make migrate

# Generate JWT secret
make jwt-secret
```

## 🚀 Deployment

### Render Deployment

1. **Connect Repository**
   - Connect your GitHub repository to Render
   - The `render.yaml` file is already configured

2. **Set Environment Variables**
   - `DATABASE_URL`: Your Supabase connection string
   - `JWT_SECRET`: Secure random string
   - `ALLOWED_ORIGINS`: Your frontend domain

3. **Deploy**
   - Render will automatically build and deploy on push

## 🔒 Security Checklist

Before production deployment:

- [ ] Set strong JWT secret
- [ ] Configure proper CORS origins
- [ ] Enable HTTPS
- [ ] Set up rate limiting
- [ ] Validate all inputs
- [ ] Use connection pooling
- [ ] Set up monitoring
- [ ] Implement backup strategy

## 📁 Project Structure

```
panic-button-backend/
├── main.go                 # Application entry point
├── go.mod                  # Go dependencies
├── Makefile               # Development commands
├── render.yaml            # Deployment config
├── env.example            # Environment template
├── cmd/migrate/           # Database migrations
├── internal/
│   ├── models/           # Data models
│   ├── handlers/         # HTTP handlers
│   ├── database/         # Database operations
│   ├── middleware/       # HTTP middleware
│   └── websocket/        # WebSocket hub
├── tests/                # Test files
└── scripts/              # Setup scripts
```

## 🆘 Troubleshooting

### Common Issues

1. **Database Connection Failed**
   - Check your Supabase credentials in `.env`
   - Ensure your IP is whitelisted in Supabase

2. **JWT Token Invalid**
   - Check `JWT_SECRET` is set in environment
   - Ensure token hasn't expired

3. **CORS Issues**
   - Update `ALLOWED_ORIGINS` in `.env`
   - Check frontend URL matches exactly

4. **WebSocket Connection Failed**
   - Ensure server is running
   - Check firewall/proxy settings

### Getting Help

- Check the logs: `go run main.go`
- Test database connection: `go run cmd/migrate/main.go`
- Verify environment: `cat .env`

## 📞 Support

- GitHub Issues: [Create an issue](https://github.com/vinniharu/panic-button-backend/issues)
- Documentation: See README.md
- API Reference: See panic_system_readme.md
