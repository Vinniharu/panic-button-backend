# React Native Setup Guide

This guide explains how to configure the Panic Button backend to work seamlessly with React Native applications.

## 🔧 CORS Configuration for React Native

The backend has been specifically configured to support React Native apps with the following features:

### Automatic Detection
The server automatically detects React Native apps by:
- **User-Agent detection**: Identifies React Native, Expo, and mobile app user agents
- **Empty Origin handling**: React Native apps typically send empty or null origins
- **Mobile app indicators**: Detects Android (okhttp) and iOS (CFNetwork) user agents

### Supported User Agents
- `ReactNative`
- `Expo`
- `react-native`
- `okhttp` (Android)
- `CFNetwork` (iOS)
- `Mobile`

## 📱 React Native Client Configuration

### 1. HTTP Client Setup

#### Using Axios
```javascript
import axios from 'axios';

const API_BASE_URL = 'http://localhost:8080'; // Development
// const API_BASE_URL = 'https://your-app.onrender.com'; // Production

const apiClient = axios.create({
  baseURL: API_BASE_URL,
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add request interceptor to include auth token
apiClient.interceptors.request.use(
  (config) => {
    const token = getStoredToken(); // Your token storage method
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

export default apiClient;
```

#### Using Fetch
```javascript
const API_BASE_URL = 'http://localhost:8080';

const apiRequest = async (endpoint, options = {}) => {
  const token = getStoredToken();
  
  const config = {
    method: 'GET',
    headers: {
      'Content-Type': 'application/json',
      ...(token && { Authorization: `Bearer ${token}` }),
    },
    ...options,
  };

  try {
    const response = await fetch(`${API_BASE_URL}${endpoint}`, config);
    
    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }
    
    return await response.json();
  } catch (error) {
    console.error('API request failed:', error);
    throw error;
  }
};
```

### 2. Authentication Example

```javascript
// Register User
const registerUser = async (userData) => {
  try {
    const response = await apiClient.post('/api/users/register', userData);
    return response.data;
  } catch (error) {
    console.error('Registration failed:', error.response?.data || error.message);
    throw error;
  }
};

// Login User
const loginUser = async (credentials) => {
  try {
    const response = await apiClient.post('/api/users/login', credentials);
    
    // Store token securely
    await storeToken(response.data.token);
    
    return response.data;
  } catch (error) {
    console.error('Login failed:', error.response?.data || error.message);
    throw error;
  }
};

// Example usage
const userData = {
  name: 'John Doe',
  email: 'john@example.com',
  phone: '+1234567890',
  password: 'SecurePassword123!',
};

registerUser(userData);
```

### 3. Panic Alert Example

```javascript
import Geolocation from '@react-native-community/geolocation';

// Trigger Panic Alert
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

// Get current position with permissions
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

### 4. Location Updates Example

```javascript
// Update location for active alert
const updateLocation = async (alertId) => {
  try {
    const position = await getCurrentPosition();
    
    const locationData = {
      alert_id: alertId,
      location: {
        latitude: position.coords.latitude,
        longitude: position.coords.longitude,
        accuracy: position.coords.accuracy,
        timestamp: new Date().toISOString(),
      },
    };

    const response = await apiClient.post('/api/panic/location', locationData);
    return response.data;
  } catch (error) {
    console.error('Location update failed:', error.response?.data || error.message);
    throw error;
  }
};
```

## 🔌 WebSocket Connection for React Native

### Using react-native-websocket

```bash
npm install react-native-websocket
```

```javascript
import Ws from 'react-native-websocket';

class PanicMonitoringService {
  constructor() {
    this.ws = null;
    this.reconnectAttempts = 0;
    this.maxReconnectAttempts = 5;
  }

  connect() {
    const wsUrl = 'ws://localhost:8080/ws/monitor'; // Development
    // const wsUrl = 'wss://your-app.onrender.com/ws/monitor'; // Production

    this.ws = new Ws(wsUrl, [], {
      // React Native specific options
      headers: {
        'User-Agent': 'ReactNative/1.0',
      },
    });

    this.ws.onopen = () => {
      console.log('Connected to monitoring station');
      this.reconnectAttempts = 0;
    };

    this.ws.onmessage = (message) => {
      try {
        const data = JSON.parse(message.data);
        this.handleMessage(data);
      } catch (error) {
        console.error('Failed to parse WebSocket message:', error);
      }
    };

    this.ws.onclose = () => {
      console.log('Disconnected from monitoring station');
      this.handleReconnect();
    };

    this.ws.onerror = (error) => {
      console.error('WebSocket error:', error);
    };
  }

  handleMessage(data) {
    switch (data.type) {
      case 'new_alert':
        this.handleNewAlert(data.alert);
        break;
      case 'location_update':
        this.handleLocationUpdate(data.alert_id, data.location);
        break;
      case 'alert_acknowledged':
        this.handleAlertAcknowledged(data.alert_id);
        break;
      case 'alert_resolved':
        this.handleAlertResolved(data.alert_id);
        break;
      default:
        console.log('Unknown message type:', data.type);
    }
  }

  handleReconnect() {
    if (this.reconnectAttempts < this.maxReconnectAttempts) {
      this.reconnectAttempts++;
      const delay = Math.pow(2, this.reconnectAttempts) * 1000; // Exponential backoff
      
      setTimeout(() => {
        console.log(`Attempting to reconnect (${this.reconnectAttempts}/${this.maxReconnectAttempts})`);
        this.connect();
      }, delay);
    }
  }

  disconnect() {
    if (this.ws) {
      this.ws.close();
    }
  }
}

export default new PanicMonitoringService();
```

## 📱 Required Permissions

### Android (android/app/src/main/AndroidManifest.xml)
```xml
<uses-permission android:name="android.permission.INTERNET" />
<uses-permission android:name="android.permission.ACCESS_FINE_LOCATION" />
<uses-permission android:name="android.permission.ACCESS_COARSE_LOCATION" />
<uses-permission android:name="android.permission.ACCESS_BACKGROUND_LOCATION" />
```

### iOS (ios/YourApp/Info.plist)
```xml
<key>NSLocationWhenInUseUsageDescription</key>
<string>This app needs location access to send panic alerts with your current location.</string>
<key>NSLocationAlwaysAndWhenInUseUsageDescription</key>
<string>This app needs location access to send panic alerts with your current location.</string>
```

## 🛡️ Security Considerations

### Token Storage
```javascript
import AsyncStorage from '@react-native-async-storage/async-storage';

const storeToken = async (token) => {
  try {
    await AsyncStorage.setItem('auth_token', token);
  } catch (error) {
    console.error('Failed to store token:', error);
  }
};

const getStoredToken = async () => {
  try {
    return await AsyncStorage.getItem('auth_token');
  } catch (error) {
    console.error('Failed to get token:', error);
    return null;
  }
};

const removeToken = async () => {
  try {
    await AsyncStorage.removeItem('auth_token');
  } catch (error) {
    console.error('Failed to remove token:', error);
  }
};
```

### Certificate Pinning (Production)
For production apps, consider implementing certificate pinning:

```javascript
import { NetworkingModule } from 'react-native';

// Add certificate pinning for production
if (__DEV__ === false) {
  // Configure certificate pinning
  NetworkingModule.addCertificatePinner({
    hostname: 'your-app.onrender.com',
    publicKeyHashes: ['your_certificate_hash'],
  });
}
```

## 🔧 Environment Configuration

### Development
```javascript
const config = {
  API_BASE_URL: 'http://localhost:8080',
  WS_URL: 'ws://localhost:8080/ws/monitor',
  ENVIRONMENT: 'development',
};
```

### Production
```javascript
const config = {
  API_BASE_URL: 'https://your-app.onrender.com',
  WS_URL: 'wss://your-app.onrender.com/ws/monitor',
  ENVIRONMENT: 'production',
};
```

## 📦 Required Dependencies

```bash
npm install axios @react-native-community/geolocation react-native-websocket @react-native-async-storage/async-storage
```

## 🧪 Testing

### Test API Connection
```javascript
const testConnection = async () => {
  try {
    const response = await apiClient.get('/health');
    console.log('API connection successful:', response.data);
  } catch (error) {
    console.error('API connection failed:', error);
  }
};
```

### Test WebSocket Connection
```javascript
const testWebSocket = () => {
  const ws = new Ws('ws://localhost:8080/ws/monitor');
  
  ws.onopen = () => {
    console.log('WebSocket connection successful');
    ws.close();
  };
  
  ws.onerror = (error) => {
    console.error('WebSocket connection failed:', error);
  };
};
```

## 🚀 Deployment Checklist

- [ ] Update API_BASE_URL for production
- [ ] Update WebSocket URL for production
- [ ] Implement certificate pinning
- [ ] Test location permissions
- [ ] Test offline handling
- [ ] Configure push notifications (if needed)
- [ ] Test on both iOS and Android devices

## 📞 Troubleshooting

### Common Issues

1. **CORS Errors**: The backend automatically handles React Native requests
2. **Location Permission Denied**: Ensure permissions are properly configured
3. **WebSocket Connection Failed**: Check network connectivity and URL
4. **Token Storage Issues**: Verify AsyncStorage is properly installed

### Debug Mode
Enable debug logging in development:

```javascript
// Enable network request logging
if (__DEV__) {
  console.log('API Request:', request);
  console.log('API Response:', response);
}
```

This setup ensures your React Native app works seamlessly with the Panic Button backend while maintaining security and performance.
