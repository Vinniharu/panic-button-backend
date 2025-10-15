# Panic Button Security System - Backend

A real-time panic button security system built with Go, featuring live location tracking and instant alert notifications to monitoring stations.

## 🚀 Overview

This backend service enables users to send panic alerts with their live location to a central monitoring station. The system supports real-time location updates via WebSocket connections and provides a comprehensive API for alert management.

**Repository:** `https://github.com/vinniharu/panic-button-backend`

## 📋 Table of Contents

- [Features](#features)
- [Tech Stack](#tech-stack)
- [System Architecture](#system-architecture)
- [Prerequisites](#prerequisites)
- [Environment Setup](#environment-setup)
- [Installation](#installation)
- [Database Schema](#database-schema)
- [API Documentation](#api-documentation)
- [WebSocket Events](#websocket-events)
- [Deployment](#deployment)
- [Security Considerations](#security-considerations)
- [Development](#development)

## ✨ Features

- **Real-time Panic Alerts**: Instant alert triggering with GPS location
- **Live Location Tracking**: Continuous location updates during active emergencies
- **WebSocket Communication**: Real-time push notifications to monitoring stations
- **Alert Management**: Acknowledge and resolve alerts with timestamps
- **User Management**: User registration and profile management
- **Multi-client Support**: Multiple monitoring stations can connect simultaneously
- **Status Tracking**: Track alert lifecycle (active → acknowledged → resolved)

## 🛠 Tech Stack

- **Language**: Go 1.21+
- **Web Framework**: Gorilla Mux
- **WebSocket**: Gorilla WebSocket
- **Database**: Supabase (PostgreSQL)
- **Hosting**: Render
- **Authentication**: JWT (to be implemented)

## 🏗 System Architecture

```
Mobile App (User) → Go Backend API → Supabase Database
                          ↓
                    WebSocket Hub
                          ↓
              Monitoring Dashboard(s)
```

### Component Breakdown

1. **Mobile App**: Sends panic alerts and location updates
2. **Go Backend**: REST API + WebSocket server
3. **Supabase**: PostgreSQL database for persistent storage
4. **WebSocket Hub**: Broadcasts real-time updates to monitoring stations
5. **Monitoring Dashboard**: Receives and displays alerts in real-time

## 📦 Prerequisites

### Required Software

- **Go**: Version 1.21 or higher
  - Install: [https://golang.org/dl/](https://golang.org/dl/)
  - Verify: `go version`

- **Git**: For version control
  - Install: [https://git-scm.com/downloads](https://git-scm.com/downloads)
  - Verify: `git --version`

- **Supabase Account**: For database
  - Sign up: [https://supabase.com](https://supabase.com)

- **Render Account**: For deployment
  - Sign up: [https://render.com](https://render.com)

### Go Dependencies

```bash
github.com/gorilla/mux v1.8.1
github.com/gorilla/websocket v1.5.1
github.com/lib/pq v1.10.9
github.com/joho/godotenv v1.5.1
github.com/golang-jwt/jwt/v5 v5.2.0
```

## ⚙️ Environment Setup

### 1. Create Supabase Project

1. Go to [https://supabase.com/dashboard](https://supabase.com/dashboard)
2. Click "New Project"
3. Fill in project details:
   - Name: `panic-button-system`
   - Database Password: (generate strong password)
   - Region: Choose closest to your users
4. Wait for project to be provisioned (~2 minutes)

### 2. Get Database Credentials

From your Supabase project dashboard:

1. Go to **Settings** → **Database**
2. Copy the following:
   - **Host**: `db.xxxxxxxxxx.supabase.co`
   - **Database name**: `postgres`
   - **Port**: `5432`
   - **User**: `postgres`
   - **Password**: (your database password)

### 3. Create Environment Variables

Create a `.env` file in the project root:

```env
# Server Configuration
PORT=8080
ENVIRONMENT=development

# Supabase Database
DB_HOST=db.xxxxxxxxxx.supabase.co
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_database_password
DB_NAME=postgres
DB_SSLMODE=require

# Connection String (alternative)
DATABASE_URL=postgresql://postgres:your_password@db.xxxxxxxxxx.supabase.co:5432/postgres?sslmode=require

# JWT Secret (generate with: openssl rand -base64 32)
JWT_SECRET=your_jwt_secret_here

# CORS Settings
ALLOWED_ORIGINS=http://localhost:3000,https://yourdomain.com

# WebSocket Configuration
WS_READ_BUFFER_SIZE=1024
WS_WRITE_BUFFER_SIZE=1024
```

## 📥 Installation

### Local Development Setup

```bash
# 1. Clone the repository
git clone https://github.com/vinniharu/panic-button-backend.git
cd panic-button-backend

# 2. Initialize Go module
go mod init github.com/vinniharu/panic-button-backend

# 3. Install dependencies
go get github.com/gorilla/mux
go get github.com/gorilla/websocket
go get github.com/lib/pq
go get github.com/joho/godotenv
go get github.com/golang-jwt/jwt/v5

# 4. Create .env file (see Environment Setup section)
cp .env.example .env
# Edit .env with your credentials

# 5. Run database migrations
go run cmd/migrate/main.go

# 6. Start the server
go run main.go
```

The server will start on `http://localhost:8080`

## 🗄 Database Schema

### Tables

#### `users`
```sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    phone VARCHAR(20) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_phone ON users(phone);
```

#### `panic_alerts`
```sql
CREATE TABLE panic_alerts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    triggered_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    acknowledged_at TIMESTAMP WITH TIME ZONE,
    resolved_at TIMESTAMP WITH TIME ZONE,
    CONSTRAINT valid_status CHECK (status IN ('active', 'acknowledged', 'resolved'))
);

CREATE INDEX idx_panic_alerts_user_id ON panic_alerts(user_id);
CREATE INDEX idx_panic_alerts_status ON panic_alerts(status);
CREATE INDEX idx_panic_alerts_triggered_at ON panic_alerts(triggered_at DESC);
```

#### `locations`
```sql
CREATE TABLE locations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    alert_id UUID NOT NULL REFERENCES panic_alerts(id) ON DELETE CASCADE,
    latitude DECIMAL(10, 8) NOT NULL,
    longitude DECIMAL(11, 8) NOT NULL,
    accuracy DECIMAL(10, 2),
    recorded_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_locations_alert_id ON locations(alert_id);
CREATE INDEX idx_locations_recorded_at ON locations(recorded_at DESC);
```

### Run Migrations in Supabase

1. Go to your Supabase project dashboard
2. Navigate to **SQL Editor**
3. Click **New Query**
4. Copy and paste the SQL schema above
5. Click **Run** to execute

## 📚 API Documentation

### Base URL
- **Development**: `http://localhost:8080`
- **Production**: `https://your-app.onrender.com`

### Authentication
Most endpoints require JWT authentication. Include the token in the Authorization header:
```
Authorization: Bearer <your_jwt_token>
```

### Endpoints

#### 1. User Registration
```http
POST /api/users/register
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com",
  "phone": "+2348012345678",
  "password": "securePassword123"
}

Response: 201 Created
{
  "id": "uuid",
  "name": "John Doe",
  "email": "john@example.com",
  "phone": "+2348012345678",
  "created_at": "2025-10-15T10:30:00Z"
}
```

#### 2. User Login
```http
POST /api/users/login
Content-Type: application/json

{
  "email": "john@example.com",
  "password": "securePassword123"
}

Response: 200 OK
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": "uuid",
    "name": "John Doe",
    "email": "john@example.com"
  }
}
```

#### 3. Trigger Panic Alert
```http
POST /api/panic/trigger
Authorization: Bearer <token>
Content-Type: application/json

{
  "user_id": "uuid",
  "location": {
    "latitude": 6.5244,
    "longitude": 3.3792,
    "accuracy": 10.5,
    "timestamp": "2025-10-15T10:30:00Z"
  }
}

Response: 201 Created
{
  "id": "uuid",
  "user_id": "uuid",
  "user": {
    "id": "uuid",
    "name": "John Doe",
    "phone": "+2348012345678",
    "email": "john@example.com"
  },
  "location": {
    "latitude": 6.5244,
    "longitude": 3.3792,
    "accuracy": 10.5,
    "timestamp": "2025-10-15T10:30:00Z"
  },
  "status": "active",
  "triggered_at": "2025-10-15T10:30:00Z"
}
```

#### 4. Update Location
```http
POST /api/panic/location
Authorization: Bearer <token>
Content-Type: application/json

{
  "alert_id": "uuid",
  "location": {
    "latitude": 6.5245,
    "longitude": 3.3793,
    "accuracy": 8.2,
    "timestamp": "2025-10-15T10:31:00Z"
  }
}

Response: 200 OK
{
  "status": "updated"
}
```

#### 5. Acknowledge Alert (Monitoring Station)
```http
POST /api/panic/{alert_id}/acknowledge
Authorization: Bearer <token>

Response: 200 OK
{
  "id": "uuid",
  "status": "acknowledged",
  "acknowledged_at": "2025-10-15T10:32:00Z"
}
```

#### 6. Resolve Alert
```http
POST /api/panic/{alert_id}/resolve
Authorization: Bearer <token>

Response: 200 OK
{
  "id": "uuid",
  "status": "resolved",
  "resolved_at": "2025-10-15T10:45:00Z"
}
```

#### 7. Get Active Alerts
```http
GET /api/panic/active
Authorization: Bearer <token>

Response: 200 OK
[
  {
    "id": "uuid",
    "user_id": "uuid",
    "user": {...},
    "location": {...},
    "status": "active",
    "triggered_at": "2025-10-15T10:30:00Z"
  }
]
```

#### 8. Get Alert History
```http
GET /api/panic/history?user_id={uuid}&limit=20&offset=0
Authorization: Bearer <token>

Response: 200 OK
{
  "total": 45,
  "alerts": [...]
}
```

## 🔌 WebSocket Events

### Connection
```javascript
const ws = new WebSocket('ws://localhost:8080/ws/monitor');
```

### Events Sent by Server

#### 1. Initial State
```json
{
  "type": "initial_state",
  "alerts": [
    {
      "id": "uuid",
      "user": {...},
      "location": {...},
      "status": "active"
    }
  ]
}
```

#### 2. New Alert
```json
{
  "type": "new_alert",
  "alert": {
    "id": "uuid",
    "user": {...},
    "location": {...},
    "status": "active",
    "triggered_at": "2025-10-15T10:30:00Z"
  }
}
```

#### 3. Location Update
```json
{
  "type": "location_update",
  "alert_id": "uuid",
  "location": {
    "latitude": 6.5245,
    "longitude": 3.3793,
    "accuracy": 8.2,
    "timestamp": "2025-10-15T10:31:00Z"
  }
}
```

#### 4. Alert Acknowledged
```json
{
  "type": "alert_acknowledged",
  "alert_id": "uuid",
  "acknowledged_at": "2025-10-15T10:32:00Z"
}
```

#### 5. Alert Resolved
```json
{
  "type": "alert_resolved",
  "alert_id": "uuid",
  "resolved_at": "2025-10-15T10:45:00Z"
}
```

## 🚀 Deployment

### Deploy to Render

#### 1. Prepare Repository

```bash
# Create render.yaml in project root
cat > render.yaml << EOF
services:
  - type: web
    name: panic-button-backend
    env: go
    buildCommand: go build -o bin/server main.go
    startCommand: ./bin/server
    envVars:
      - key: PORT
        value: 10000
      - key: DATABASE_URL
        sync: false
      - key: JWT_SECRET
        generateValue: true
      - key: ENVIRONMENT
        value: production
EOF

# Commit and push
git add .
git commit -m "Add Render configuration"
git push origin main
```

#### 2. Deploy on Render

1. Go to [https://dashboard.render.com](https://dashboard.render.com)
2. Click **New +** → **Web Service**
3. Connect your GitHub repository: `vinniharu/panic-button-backend`
4. Configure:
   - **Name**: `panic-button-backend`
   - **Environment**: `Go`
   - **Build Command**: `go build -o bin/server main.go`
   - **Start Command**: `./bin/server`
   - **Instance Type**: Free (or paid for production)

5. Add Environment Variables:
   - `DATABASE_URL`: Your Supabase connection string
   - `JWT_SECRET`: (auto-generated or custom)
   - `ALLOWED_ORIGINS`: Your frontend URL
   - `ENVIRONMENT`: production

6. Click **Create Web Service**

#### 3. Database Connection

Ensure your Supabase database allows connections from Render:
1. Go to Supabase Dashboard → Settings → Database
2. Add Render's IP ranges to allowed connections (or use connection pooling)

### Health Check Endpoint

Add this endpoint for Render's health checks:

```go
r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(map[string]string{
        "status": "healthy",
        "timestamp": time.Now().Format(time.RFC3339),
    })
})
```

## 🔒 Security Considerations

### Current Implementation

⚠️ **IMPORTANT**: The current codebase uses simplified security for development. Implement these before production:

### Required Security Enhancements

1. **JWT Authentication**
   - Implement token-based authentication
   - Add token refresh mechanism
   - Set appropriate expiration times

2. **Password Hashing**
   - Use bcrypt for password hashing
   - Set appropriate cost factor (12-14)

3. **Rate Limiting**
   - Limit API requests per IP/user
   - Implement exponential backoff for failed attempts

4. **Input Validation**
   - Validate all user inputs
   - Sanitize data before database insertion
   - Use prepared statements (already in place)

5. **HTTPS Only**
   - Enforce HTTPS in production
   - Use secure cookies
   - Set HSTS headers

6. **CORS Configuration**
   - Restrict allowed origins to known domains
   - Don't use wildcard (*) in production

7. **Database Security**
   - Use connection pooling
   - Implement query timeouts
   - Regular backup schedule

8. **WebSocket Security**
   - Authenticate WebSocket connections
   - Implement connection rate limiting
   - Validate message origins

### Environment Variables Security

- Never commit `.env` file to Git
- Use Render's environment variable encryption
- Rotate secrets regularly

## 🔧 Development

### Project Structure

```
panic-button-backend/
├── main.go                 # Application entry point
├── go.mod                  # Go module dependencies
├── go.sum                  # Dependency checksums
├── .env                    # Environment variables (not in Git)
├── .env.example           # Example environment variables
├── .gitignore             # Git ignore rules
├── render.yaml            # Render deployment config
├── README.md              # This file
│
├── cmd/
│   └── migrate/
│       └── main.go        # Database migration tool
│
├── internal/
│   ├── models/            # Data models
│   │   ├── user.go
│   │   ├── alert.go
│   │   └── location.go
│   │
│   ├── handlers/          # HTTP handlers
│   │   ├── auth.go
│   │   ├── panic.go
│   │   └── websocket.go
│   │
│   ├── database/          # Database operations
│   │   ├── db.go
│   │   └── queries.go
│   │
│   ├── middleware/        # HTTP middleware
│   │   ├── auth.go
│   │   ├── cors.go
│   │   └── logging.go
│   │
│   └── websocket/         # WebSocket hub
│       └── hub.go
│
└── tests/                 # Test files
    ├── api_test.go
    └── websocket_test.go
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific test
go test -v ./tests -run TestPanicAlert
```

### Local Development Tips

1. **Hot Reload**: Use `air` for automatic reloading
   ```bash
   go install github.com/cosmtrek/air@latest
   air
   ```

2. **Database GUI**: Use Supabase Studio or TablePlus to view data

3. **API Testing**: Use Postman, Insomnia, or curl
   ```bash
   # Test panic trigger
   curl -X POST http://localhost:8080/api/panic/trigger \
     -H "Content-Type: application/json" \
     -H "Authorization: Bearer YOUR_TOKEN" \
     -d '{"user_id": "uuid", "location": {...}}'
   ```

4. **WebSocket Testing**: Use websocat or browser console
   ```bash
   # Install websocat
   brew install websocat
   
   # Connect to WebSocket
   websocat ws://localhost:8080/ws/monitor
   ```

### Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/amazing-feature`
3. Commit changes: `git commit -m 'Add amazing feature'`
4. Push to branch: `git push origin feature/amazing-feature`
5. Open a Pull Request

## 📞 Support

- **GitHub Issues**: [https://github.com/vinniharu/panic-button-backend/issues](https://github.com/vinniharu/panic-button-backend/issues)
- **Documentation**: This README
- **Email**: support@yourdomain.com

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🙏 Acknowledgments

- Gorilla WebSocket team
- Supabase team
- Render hosting platform
- Go community

---

**Note**: This is a security-critical application. Please review and implement all security recommendations before deploying to production.