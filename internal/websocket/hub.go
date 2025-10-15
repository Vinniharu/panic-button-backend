package websocket

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/vinniharu/panic-button-backend/internal/models"
)

// Hub maintains the set of active clients and broadcasts messages to the clients
type Hub struct {
	// Registered clients
	clients map[*Client]bool

	// Inbound messages from the clients
	broadcast chan []byte

	// Register requests from the clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Mutex for thread-safe operations
	mutex sync.RWMutex
}

// Client represents a websocket client
type Client struct {
	hub *Hub

	// The websocket connection
	conn *websocket.Conn

	// Buffered channel of outbound messages
	send chan []byte
}

// Message represents a websocket message
type Message struct {
	Type      string      `json:"type"`
	Alert     interface{} `json:"alert,omitempty"`
	AlertID   string      `json:"alert_id,omitempty"`
	Location  interface{} `json:"location,omitempty"`
	Alerts    interface{} `json:"alerts,omitempty"`
	Timestamp string      `json:"timestamp,omitempty"`
}

// NewHub creates a new WebSocket hub
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// Run starts the hub
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mutex.Lock()
			h.clients[client] = true
			h.mutex.Unlock()
			log.Printf("WebSocket client connected. Total clients: %d", len(h.clients))

			// Send initial state to the new client
			h.sendInitialState(client)

		case client := <-h.unregister:
			h.mutex.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mutex.Unlock()
			log.Printf("WebSocket client disconnected. Total clients: %d", len(h.clients))

		case message := <-h.broadcast:
			h.mutex.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mutex.RUnlock()
		}
	}
}

// sendInitialState sends the current state to a newly connected client
func (h *Hub) sendInitialState(client *Client) {
	// This would typically fetch active alerts from the database
	// For now, we'll send an empty initial state
	message := Message{
		Type:   "initial_state",
		Alerts: []models.PanicAlert{},
	}

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling initial state: %v", err)
		return
	}

	select {
	case client.send <- data:
	default:
		close(client.send)
		h.mutex.Lock()
		delete(h.clients, client)
		h.mutex.Unlock()
	}
}

// BroadcastNewAlert broadcasts a new alert to all connected clients
func (h *Hub) BroadcastNewAlert(alert models.PanicAlert) {
	message := Message{
		Type:  "new_alert",
		Alert: alert,
	}

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling new alert: %v", err)
		return
	}

	h.broadcast <- data
}

// BroadcastLocationUpdate broadcasts a location update to all connected clients
func (h *Hub) BroadcastLocationUpdate(alertID string, location models.LocationResponse) {
	message := Message{
		Type:     "location_update",
		AlertID:  alertID,
		Location: location,
	}

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling location update: %v", err)
		return
	}

	h.broadcast <- data
}

// BroadcastAlertAcknowledged broadcasts an alert acknowledgment to all connected clients
func (h *Hub) BroadcastAlertAcknowledged(alertID string) {
	message := Message{
		Type:      "alert_acknowledged",
		AlertID:   alertID,
		Timestamp: time.Now().Format(time.RFC3339),
	}

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling alert acknowledged: %v", err)
		return
	}

	h.broadcast <- data
}

// BroadcastAlertResolved broadcasts an alert resolution to all connected clients
func (h *Hub) BroadcastAlertResolved(alertID string) {
	message := Message{
		Type:      "alert_resolved",
		AlertID:   alertID,
		Timestamp: time.Now().Format(time.RFC3339),
	}

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling alert resolved: %v", err)
		return
	}

	h.broadcast <- data
}

// BroadcastInitialState broadcasts the initial state to all connected clients
func (h *Hub) BroadcastInitialState(alerts []models.PanicAlert) {
	message := Message{
		Type:   "initial_state",
		Alerts: alerts,
	}

	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling initial state: %v", err)
		return
	}

	h.broadcast <- data
}

// GetClientCount returns the number of connected clients
func (h *Hub) GetClientCount() int {
	h.mutex.RLock()
	defer h.mutex.RUnlock()
	return len(h.clients)
}
