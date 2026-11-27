package sse

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Client merepresentasikan satu koneksi aktif SSE milik user
type Client struct {
	UserID uint
	send   chan []byte
}

// Manager mengelola koneksi SSE berbasis UserID di memori server
type Manager struct {
	mu      sync.RWMutex
	clients map[uint]map[*Client]struct{}
}

var (
	globalManager *Manager
	once          sync.Once
)

// GetManager mengembalikan singleton instance SSE Manager
func GetManager() *Manager {
	once.Do(func() {
		globalManager = &Manager{
			clients: make(map[uint]map[*Client]struct{}),
		}
	})
	return globalManager
}

// Register mendaftarkan client baru untuk UserID tertentu
func (m *Manager) register(client *Client) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.clients[client.UserID]; !exists {
		m.clients[client.UserID] = make(map[*Client]struct{})
	}
	m.clients[client.UserID][client] = struct{}{}
}

// Unregister menghapus client saat koneksi terputus
func (m *Manager) unregister(client *Client) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if userClients, exists := m.clients[client.UserID]; exists {
		delete(userClients, client)
		close(client.send)
		if len(userClients) == 0 {
			delete(m.clients, client.UserID)
		}
	}
}

// BroadcastToUser mengirim pesan event SSE ke seluruh koneksi aktif milik UserID tertentu
func (m *Manager) BroadcastToUser(userID uint, eventName string, data interface{}) {
	payloadBytes, err := json.Marshal(data)
	if err != nil {
		log.Printf("[sse] Gagal marshal payload event %s untuk user %d: %v", eventName, userID, err)
		return
	}

	formattedMsg := fmt.Sprintf("event: %s\ndata: %s\n\n", eventName, string(payloadBytes))
	msgBytes := []byte(formattedMsg)

	m.mu.RLock()
	defer m.mu.RUnlock()

	userClients, exists := m.clients[userID]
	if !exists || len(userClients) == 0 {
		return
	}

	for client := range userClients {
		select {
		case client.send <- msgBytes:
		default:
			log.Printf("[sse] Buffer penuh untuk client user %d, pesan dilewati", userID)
		}
	}
}

// HandleStream melayani koneksi HTTP SSE (/api/notifications/stream)
func (m *Manager) HandleStream(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, gin.H{"success": false, "message": "Unauthorized"})
		return
	}
	userID := userIDVal.(uint)

	// Set SSE HTTP Headers
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no") // Mencegah reverse proxy (Nginx) mem-buffer response
	c.Writer.Flush()

	client := &Client{
		UserID: userID,
		send:   make(chan []byte, 32),
	}
	m.register(client)
	defer m.unregister(client)

	// Heartbeat ticker setiap 15 detik
	heartbeatTicker := time.NewTicker(15 * time.Second)
	defer heartbeatTicker.Stop()

	// Kirim pesan salam / koneksi terhubung
	initMsg := []byte("event: connected\ndata: {\"status\":\"ok\"}\n\n")
	_, _ = c.Writer.Write(initMsg)
	c.Writer.Flush()

	ctx := c.Request.Context()

	c.Stream(func(w io.Writer) bool {
		select {
		case <-ctx.Done():
			return false
		case msg, ok := <-client.send:
			if !ok {
				return false
			}
			_, err := w.Write(msg)
			if err != nil {
				return false
			}
			c.Writer.Flush()
			return true
		case <-heartbeatTicker.C:
			// Komentar SSE (diawali tanda titik dua) sebagai heartbeat tanpa men-trigger event listener client
			_, err := w.Write([]byte(": heartbeat\n\n"))
			if err != nil {
				return false
			}
			c.Writer.Flush()
			return true
		}
	})
}
