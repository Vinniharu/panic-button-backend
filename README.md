# Panic Button Security System - Backend

A real-time panic button security system built with Go, featuring live location tracking and instant alert notifications to monitoring stations.

## 🚀 Quick Start

### Prerequisites

- Go 1.21+
- Supabase account
- Git

### Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/vinniharu/panic-button-backend.git
   cd panic-button-backend
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Set up environment variables**
   ```bash
   cp env.example .env
   # Edit .env with your Supabase credentials
   ```

4. **Run database migrations**
   ```bash
   go run cmd/migrate/main.go
   ```

5. **Start the server**
   ```bash
   go run main.go
   ```

The server will start on `http://localhost:8080`

## 📚 API Endpoints

### Authentication
- `POST /api/users/register` - Register a new user
- `POST /api/users/login` - Login user

### Panic Alerts
- `POST /api/panic/trigger` - Trigger a panic alert
- `POST /api/panic/location` - Update location for active alert
- `GET /api/panic/active` - Get all active alerts
- `GET /api/panic/history` - Get alert history
- `POST /api/panic/{alert_id}/acknowledge` - Acknowledge an alert
- `POST /api/panic/{alert_id}/resolve` - Resolve an alert

### WebSocket
- `WS /ws/monitor` - Real-time monitoring connection

### Health Check
- `GET /health` - Server health status

## 🔌 WebSocket Events

The WebSocket endpoint broadcasts real-time updates:

- `initial_state` - Current active alerts when connecting
- `new_alert` - New panic alert triggered
- `location_update` - Location update for active alert
- `alert_acknowledged` - Alert has been acknowledged
- `alert_resolved` - Alert has been resolved

## 🚀 Deployment

Deploy to Render with the included `render.yaml` configuration:

1. Connect your GitHub repository to Render
2. Add environment variables (DATABASE_URL, JWT_SECRET)
3. Deploy automatically on push

## 🔒 Security

⚠️ **Important**: This is a development version. For production:

- Implement proper JWT expiration
- Add rate limiting
- Use HTTPS only
- Validate all inputs
- Implement proper CORS policies

## 📄 License

MIT License - see LICENSE file for details.
