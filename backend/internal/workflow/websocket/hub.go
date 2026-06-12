package websocket

import (
	"encoding/json"
	"log"
	"sync"
)

// Hub manages WebSocket connections
type Hub struct {
	// Registered clients, mapped by project ID
	clients map[uint64]map[*Client]bool
	
	// Inbound messages from the clients
	broadcast chan *Message
	
	// Register requests from the clients
	register chan *Client
	
	// Unregister requests from clients
	unregister chan *Client
	
	mu sync.RWMutex
}

// Message represents a WebSocket message
type Message struct {
	Type      string      `json:"type"`
	ProjectID uint64      `json:"project_id"`
	Stage     string      `json:"stage,omitempty"`
	Status    string      `json:"status,omitempty"`
	Progress  int         `json:"progress,omitempty"`
	Data      interface{} `json:"data,omitempty"`
	Message   string      `json:"message,omitempty"`
}

// NewHub creates a new hub
func NewHub() *Hub {
	return &Hub{
		broadcast:  make(chan *Message),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[uint64]map[*Client]bool),
	}
}

// Run starts the hub
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			if h.clients[client.projectID] == nil {
				h.clients[client.projectID] = make(map[*Client]bool)
			}
			h.clients[client.projectID][client] = true
			h.mu.Unlock()
			log.Printf("[WebSocket] Client connected to project %d", client.projectID)
			
		case client := <-h.unregister:
			h.mu.Lock()
			if clients, ok := h.clients[client.projectID]; ok {
				if _, ok := clients[client]; ok {
					delete(clients, client)
					close(client.send)
					if len(clients) == 0 {
						delete(h.clients, client.projectID)
					}
				}
			}
			h.mu.Unlock()
			log.Printf("[WebSocket] Client disconnected from project %d", client.projectID)
			
		case message := <-h.broadcast:
			h.mu.RLock()
			clients := h.clients[message.ProjectID]
			h.mu.RUnlock()
			
			for client := range clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					h.mu.Lock()
					delete(h.clients[message.ProjectID], client)
					if len(h.clients[message.ProjectID]) == 0 {
						delete(h.clients, message.ProjectID)
					}
					h.mu.Unlock()
				}
			}
		}
	}
}

// Broadcast sends a message to all clients of a project
func (h *Hub) Broadcast(message *Message) {
	h.broadcast <- message
}

// BroadcastStageStatus broadcasts a stage status update
func (h *Hub) BroadcastStageStatus(projectID uint64, stage string, status string, progress int, message string) {
	msg := &Message{
		Type:      "stage_status",
		ProjectID: projectID,
		Stage:     stage,
		Status:    status,
		Progress:  progress,
		Message:   message,
	}
	h.Broadcast(msg)
}

// BroadcastData broadcasts data to clients
func (h *Hub) BroadcastData(projectID uint64, dataType string, data interface{}) {
	msg := &Message{
		Type:      dataType,
		ProjectID: projectID,
		Data:      data,
	}
	h.Broadcast(msg)
}

// ToJSON converts a message to JSON
func (m *Message) ToJSON() ([]byte, error) {
	return json.Marshal(m)
}
