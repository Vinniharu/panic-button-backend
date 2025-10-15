# Panic Button Security System - API Documentation

A comprehensive real-time panic button security system with live location tracking and instant alert notifications.

## 🚀 Base URL

- **Development**: `http://localhost:8080`
- **Production**: `https://your-app.onrender.com`

## 🔐 Authentication

Most endpoints require JWT authentication. Include the token in the Authorization header:

```
Authorization: Bearer <your_jwt_token>
```

### React Native Support
The API is fully compatible with React Native apps. The server automatically detects React Native requests and handles CORS appropriately:

- **Automatic Detection**: Server detects React Native apps by User-Agent
- **Empty Origin Handling**: Supports requests with null/undefined origins
- **Mobile App Support**: Compatible with Android (okhttp) and iOS (CFNetwork) user agents

## 📚 API Endpoints

### 1. Health Check

Check if the server is running and healthy.

**Endpoint:** `GET /health`

**Headers:** None required

**Response:**
```json
{
  "status": "healthy",
  "timestamp": "2025-01-15T10:30:00Z"
}
```

**Status Codes:**
- `200 OK` - Server is healthy

---

### 2. User Registration

Register a new user in the system.

**Endpoint:** `POST /api/users/register`

**Headers:**
```
Content-Type: application/json
```

**Request Body:**
```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "phone": "+1234567890",
  "password": "SecurePassword123!"
}
```

**Validation Rules:**
- **name**: Required, 2-255 characters
- **email**: Required, valid email format
- **phone**: Required, valid international format (+1234567890)
- **password**: Required, minimum 8 characters, must contain:
  - At least one uppercase letter
  - At least one lowercase letter
  - At least one digit
  - At least one special character

**Response:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "John Doe",
  "email": "john@example.com",
  "phone": "+1234567890",
  "created_at": "2025-01-15T10:30:00Z"
}
```

**Status Codes:**
- `201 Created` - User registered successfully
- `400 Bad Request` - Validation errors
- `409 Conflict` - Email already exists

**Validation Error Response:**
```json
{
  "error": "Validation failed",
  "details": [
    {
      "field": "password",
      "message": "Password must contain at least one uppercase letter"
    }
  ]
}
```

---

### 3. User Login

Authenticate a user and receive a JWT token.

**Endpoint:** `POST /api/users/login`

**Headers:**
```
Content-Type: application/json
```

**Request Body:**
```json
{
  "email": "john@example.com",
  "password": "SecurePassword123!"
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "+1234567890",
    "created_at": "2025-01-15T10:30:00Z"
  }
}
```

**Status Codes:**
- `200 OK` - Login successful
- `400 Bad Request` - Missing required fields
- `401 Unauthorized` - Invalid credentials

---

### 4. Trigger Panic Alert

Create a new panic alert with location information.

**Endpoint:** `POST /api/panic/trigger`

**Headers:**
```
Content-Type: application/json
Authorization: Bearer <your_jwt_token>
```

**Request Body:**
```json
{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "location": {
    "latitude": 40.7128,
    "longitude": -74.0060,
    "accuracy": 10.5,
    "timestamp": "2025-01-15T10:30:00Z"
  }
}
```

**Validation Rules:**
- **user_id**: Required, valid UUID
- **latitude**: Required, between -90 and 90
- **longitude**: Required, between -180 and 180
- **accuracy**: Optional, between 0 and 100 meters
- **timestamp**: Required, ISO 8601 format

**Response:**
```json
{
  "id": "660e8400-e29b-41d4-a716-446655440001",
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "John Doe",
    "phone": "+1234567890",
    "email": "john@example.com"
  },
  "location": {
    "id": "770e8400-e29b-41d4-a716-446655440002",
    "alert_id": "660e8400-e29b-41d4-a716-446655440001",
    "latitude": 40.7128,
    "longitude": -74.0060,
    "accuracy": 10.5,
    "recorded_at": "2025-01-15T10:30:00Z"
  },
  "status": "active",
  "triggered_at": "2025-01-15T10:30:00Z"
}
```

**Status Codes:**
- `201 Created` - Alert created successfully
- `400 Bad Request` - Validation errors
- `401 Unauthorized` - Invalid token
- `404 Not Found` - User not found

---

### 5. Update Location

Update location for an active panic alert.

**Endpoint:** `POST /api/panic/location`

**Headers:**
```
Content-Type: application/json
Authorization: Bearer <your_jwt_token>
```

**Request Body:**
```json
{
  "alert_id": "660e8400-e29b-41d4-a716-446655440001",
  "location": {
    "latitude": 40.7130,
    "longitude": -74.0062,
    "accuracy": 8.2,
    "timestamp": "2025-01-15T10:31:00Z"
  }
}
```

**Response:**
```json
{
  "status": "updated"
}
```

**Status Codes:**
- `200 OK` - Location updated successfully
- `400 Bad Request` - Validation errors
- `401 Unauthorized` - Invalid token

---

### 6. Get Active Alerts

Retrieve all currently active panic alerts.

**Endpoint:** `GET /api/panic/active`

**Headers:**
```
Authorization: Bearer <your_jwt_token>
```

**Response:**
```json
[
  {
    "id": "660e8400-e29b-41d4-a716-446655440001",
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "user": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "John Doe",
      "email": "john@example.com",
      "phone": "+1234567890"
    },
    "location": {
      "id": "770e8400-e29b-41d4-a716-446655440002",
      "alert_id": "660e8400-e29b-41d4-a716-446655440001",
      "latitude": 40.7128,
      "longitude": -74.0060,
      "accuracy": 10.5,
      "recorded_at": "2025-01-15T10:30:00Z"
    },
    "status": "active",
    "triggered_at": "2025-01-15T10:30:00Z"
  }
]
```

**Status Codes:**
- `200 OK` - Active alerts retrieved
- `401 Unauthorized` - Invalid token

---

### 7. Get Alert History

Retrieve alert history with pagination support.

**Endpoint:** `GET /api/panic/history`

**Headers:**
```
Authorization: Bearer <your_jwt_token>
```

**Query Parameters:**
- `user_id` (optional): Filter by user ID
- `limit` (optional): Number of results per page (default: 20)
- `offset` (optional): Number of results to skip (default: 0)

**Example:** `GET /api/panic/history?user_id=550e8400-e29b-41d4-a716-446655440000&limit=10&offset=0`

**Response:**
```json
{
  "total": 45,
  "alerts": [
    {
      "id": "660e8400-e29b-41d4-a716-446655440001",
      "user_id": "550e8400-e29b-41d4-a716-446655440000",
      "user": {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "name": "John Doe",
        "email": "john@example.com",
        "phone": "+1234567890"
      },
      "location": {
        "id": "770e8400-e29b-41d4-a716-446655440002",
        "alert_id": "660e8400-e29b-41d4-a716-446655440001",
        "latitude": 40.7128,
        "longitude": -74.0060,
        "accuracy": 10.5,
        "recorded_at": "2025-01-15T10:30:00Z"
      },
      "status": "resolved",
      "triggered_at": "2025-01-15T10:30:00Z",
      "acknowledged_at": "2025-01-15T10:32:00Z",
      "resolved_at": "2025-01-15T10:45:00Z"
    }
  ]
}
```

**Status Codes:**
- `200 OK` - Alert history retrieved
- `401 Unauthorized` - Invalid token

---

### 8. Acknowledge Alert

Mark a panic alert as acknowledged (monitoring station action).

**Endpoint:** `POST /api/panic/{alert_id}/acknowledge`

**Headers:**
```
Authorization: Bearer <your_jwt_token>
```

**URL Parameters:**
- `alert_id`: UUID of the alert to acknowledge

**Example:** `POST /api/panic/660e8400-e29b-41d4-a716-446655440001/acknowledge`

**Response:**
```json
{
  "id": "660e8400-e29b-41d4-a716-446655440001",
  "status": "acknowledged",
  "acknowledged_at": "2025-01-15T10:32:00Z"
}
```

**Status Codes:**
- `200 OK` - Alert acknowledged successfully
- `400 Bad Request` - Alert not found or already processed
- `401 Unauthorized` - Invalid token

---

### 9. Resolve Alert

Mark a panic alert as resolved.

**Endpoint:** `POST /api/panic/{alert_id}/resolve`

**Headers:**
```
Authorization: Bearer <your_jwt_token>
```

**URL Parameters:**
- `alert_id`: UUID of the alert to resolve

**Example:** `POST /api/panic/660e8400-e29b-41d4-a716-446655440001/resolve`

**Response:**
```json
{
  "id": "660e8400-e29b-41d4-a716-446655440001",
  "status": "resolved",
  "resolved_at": "2025-01-15T10:45:00Z"
}
```

**Status Codes:**
- `200 OK` - Alert resolved successfully
- `400 Bad Request` - Alert not found or already resolved
- `401 Unauthorized` - Invalid token

---

## 🔌 WebSocket Events

### Connection

Connect to the WebSocket endpoint for real-time updates:

```javascript
const ws = new WebSocket('ws://localhost:8080/ws/monitor');
```

### Events Received

#### 1. Initial State
Sent when a client first connects to receive current active alerts.

```json
{
  "type": "initial_state",
  "alerts": [
    {
      "id": "660e8400-e29b-41d4-a716-446655440001",
      "user": {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "name": "John Doe",
        "email": "john@example.com",
        "phone": "+1234567890"
      },
      "location": {
        "latitude": 40.7128,
        "longitude": -74.0060,
        "accuracy": 10.5,
        "timestamp": "2025-01-15T10:30:00Z"
      },
      "status": "active"
    }
  ]
}
```

#### 2. New Alert
Sent when a new panic alert is triggered.

```json
{
  "type": "new_alert",
  "alert": {
    "id": "660e8400-e29b-41d4-a716-446655440001",
    "user": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "John Doe",
      "email": "john@example.com",
      "phone": "+1234567890"
    },
    "location": {
      "latitude": 40.7128,
      "longitude": -74.0060,
      "accuracy": 10.5,
      "timestamp": "2025-01-15T10:30:00Z"
    },
    "status": "active",
    "triggered_at": "2025-01-15T10:30:00Z"
  }
}
```

#### 3. Location Update
Sent when location is updated for an active alert.

```json
{
  "type": "location_update",
  "alert_id": "660e8400-e29b-41d4-a716-446655440001",
  "location": {
    "latitude": 40.7130,
    "longitude": -74.0062,
    "accuracy": 8.2,
    "timestamp": "2025-01-15T10:31:00Z"
  }
}
```

#### 4. Alert Acknowledged
Sent when an alert is acknowledged by a monitoring station.

```json
{
  "type": "alert_acknowledged",
  "alert_id": "660e8400-e29b-41d4-a716-446655440001",
  "acknowledged_at": "2025-01-15T10:32:00Z"
}
```

#### 5. Alert Resolved
Sent when an alert is marked as resolved.

```json
{
  "type": "alert_resolved",
  "alert_id": "660e8400-e29b-41d4-a716-446655440001",
  "resolved_at": "2025-01-15T10:45:00Z"
}
```

---

## 🛡️ Security Features

### Rate Limiting
- **100 requests per minute** per IP address
- Returns `429 Too Many Requests` when exceeded

### Input Validation
- All inputs are validated and sanitized
- Detailed validation error responses
- Request body size limited to 1MB

### Security Headers
- `Strict-Transport-Security` (HTTPS enforcement)
- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY`
- `X-XSS-Protection: 1; mode=block`
- `Content-Security-Policy`

### CORS Protection
- Configurable allowed origins
- No wildcard origins in production
- Preflight request handling

---

## 📊 Error Responses

### Standard Error Format
```json
{
  "error": "Error message description"
}
```

### Validation Error Format
```json
{
  "error": "Validation failed",
  "details": [
    {
      "field": "field_name",
      "message": "Specific validation error message"
    }
  ]
}
```

### Common Status Codes
- `200 OK` - Success
- `201 Created` - Resource created
- `400 Bad Request` - Invalid request
- `401 Unauthorized` - Authentication required
- `403 Forbidden` - Access denied
- `404 Not Found` - Resource not found
- `409 Conflict` - Resource already exists
- `429 Too Many Requests` - Rate limit exceeded
- `500 Internal Server Error` - Server error

---

## 🧪 Testing Examples

### cURL Examples

#### Register User
```bash
curl -X POST http://localhost:8080/api/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "+1234567890",
    "password": "SecurePassword123!"
  }'
```

#### Login
```bash
curl -X POST http://localhost:8080/api/users/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "SecurePassword123!"
  }'
```

#### Trigger Panic Alert
```bash
curl -X POST http://localhost:8080/api/panic/trigger \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "location": {
      "latitude": 40.7128,
      "longitude": -74.0060,
      "accuracy": 10.5,
      "timestamp": "2025-01-15T10:30:00Z"
    }
  }'
```

### JavaScript Examples

#### WebSocket Connection (Web)
```javascript
const ws = new WebSocket('ws://localhost:8080/ws/monitor');

ws.onopen = function() {
    console.log('Connected to monitoring station');
};

ws.onmessage = function(event) {
    const data = JSON.parse(event.data);
    console.log('Received:', data);
    
    switch(data.type) {
        case 'new_alert':
            handleNewAlert(data.alert);
            break;
        case 'location_update':
            updateLocation(data.alert_id, data.location);
            break;
        case 'alert_acknowledged':
            markAlertAcknowledged(data.alert_id);
            break;
        case 'alert_resolved':
            markAlertResolved(data.alert_id);
            break;
    }
};

function handleNewAlert(alert) {
    // Display new alert on monitoring dashboard
    console.log('New panic alert:', alert);
}
```

#### React Native Examples

##### API Client Setup
```javascript
import axios from 'axios';

const API_BASE_URL = 'http://localhost:8080'; // Development
const apiClient = axios.create({
  baseURL: API_BASE_URL,
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add auth token to requests
apiClient.interceptors.request.use((config) => {
  const token = getStoredToken();
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});
```

##### Trigger Panic Alert (React Native)
```javascript
import Geolocation from '@react-native-community/geolocation';

const triggerPanicAlert = async (userId) => {
  try {
    // Get current location
    const position = await getCurrentPosition();
    
    const alertData = {
      user_id: userId,
      location: {
        latitude: position.coords.latitude,
        longitude: position.coords.longitude,
        accuracy: position.coords.accuracy,
        timestamp: new Date().toISOString(),
      },
    };

    const response = await apiClient.post('/api/panic/trigger', alertData);
    return response.data;
  } catch (error) {
    console.error('Panic alert failed:', error.response?.data || error.message);
    throw error;
  }
};

const getCurrentPosition = () => {
  return new Promise((resolve, reject) => {
    Geolocation.getCurrentPosition(
      (position) => resolve(position),
      (error) => reject(error),
      {
        enableHighAccuracy: true,
        timeout: 15000,
        maximumAge: 10000,
      }
    );
  });
};
```

##### WebSocket Connection (React Native)
```javascript
import Ws from 'react-native-websocket';

const ws = new Ws('ws://localhost:8080/ws/monitor', [], {
  headers: {
    'User-Agent': 'ReactNative/1.0',
  },
});

ws.onopen = () => {
  console.log('Connected to monitoring station');
};

ws.onmessage = (message) => {
  const data = JSON.parse(message.data);
  // Handle message based on type
  console.log('Received:', data);
};
```

---

## 🔧 Development Setup

### Prerequisites
- Go 1.21+
- Supabase account
- Git

### Quick Start
```bash
# Clone repository
git clone https://github.com/vinniharu/panic-button-backend.git
cd panic-button-backend

# Install dependencies
go mod tidy

# Configure environment
cp env.example .env
# Edit .env with your Supabase credentials

# Run database migrations
go run cmd/migrate/main.go

# Start server
go run main.go
```

### Environment Variables
```env
PORT=8080
ENVIRONMENT=development
DATABASE_URL=postgresql://...
JWT_SECRET=your_secure_secret_here
ALLOWED_ORIGINS=http://localhost:3000,https://yourdomain.com
```

---

## 🚀 Production Deployment

### Render Deployment
1. Push code to GitHub
2. Connect repository to Render
3. Set environment variables
4. Deploy automatically

### Security Checklist
- [ ] Set strong JWT secret (32+ characters)
- [ ] Configure proper CORS origins
- [ ] Enable HTTPS
- [ ] Set up monitoring
- [ ] Configure backups

---

## 📞 Support

- **GitHub Issues**: [Create an issue](https://github.com/vinniharu/panic-button-backend/issues)
- **Documentation**: This file
- **API Version**: v1.0

---

**Note**: This is a security-critical application. Please review and implement all security recommendations before deploying to production.
