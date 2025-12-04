// Copyright (c) 2025 Steve
//
// This file is part of SecureBridge.
//
// SecureBridge is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// SecureBridge is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with SecureBridge. If not, see <https://www.gnu.org/licenses/>.
package websocket

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/steowens/securebridge/internal/config"
	"github.com/steowens/securebridge/internal/protocol"
)

// MessageHandler is a function that handles incoming messages
type MessageHandler func(*protocol.Message) error

// BridgeClient represents a WebSocket client connection to the bridge server
type BridgeClient struct {
	config          *config.ClientConfig
	conn            *websocket.Conn
	mu              sync.Mutex
	connected       bool
	stopCh          chan struct{}
	messageHandler  MessageHandler
	reconnectTicker *time.Ticker
}

// NewBridgeClient creates a new bridge client
func NewBridgeClient(cfg *config.ClientConfig, handler MessageHandler) *BridgeClient {
	return &BridgeClient{
		config:         cfg,
		stopCh:         make(chan struct{}),
		messageHandler: handler,
	}
}

// Connect establishes a WebSocket connection to the bridge server
func (c *BridgeClient) Connect() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Construct WebSocket URL with API key
	url := fmt.Sprintf("%s?api_key=%s", c.config.Client.ServerURL, c.config.Client.APIKey)

	// Connect to server
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		return fmt.Errorf("failed to connect to server: %w", err)
	}

	c.conn = conn
	c.connected = true

	log.Printf("Connected to bridge server: %s", c.config.Client.ServerURL)

	// Send registration message
	if err := c.register(); err != nil {
		conn.Close()
		c.connected = false
		return fmt.Errorf("failed to register: %w", err)
	}

	// Start message handler
	go c.handleMessages()

	// Start heartbeat
	go c.sendHeartbeats()

	return nil
}

// Disconnect closes the WebSocket connection
func (c *BridgeClient) Disconnect() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.connected && c.conn != nil {
		c.conn.Close()
		c.connected = false
	}
}

// Run starts the client and handles reconnection logic
func (c *BridgeClient) Run() {
	for {
		// Try to connect
		if err := c.Connect(); err != nil {
			log.Printf("Connection failed: %v, retrying in %v", err, c.config.Connection.ReconnectInterval)
			time.Sleep(c.config.Connection.ReconnectInterval)
			continue
		}

		// Wait for disconnection
		<-c.stopCh

		// Check if we should reconnect
		if !c.config.Connection.Reconnect {
			break
		}

		log.Printf("Reconnecting in %v", c.config.Connection.ReconnectInterval)
		time.Sleep(c.config.Connection.ReconnectInterval)
	}
}

// Stop stops the client
func (c *BridgeClient) Stop() {
	close(c.stopCh)
	c.Disconnect()
}

// register sends a registration message to the server
func (c *BridgeClient) register() error {
	msg := &protocol.Message{
		ID:        fmt.Sprintf("reg-%d", time.Now().Unix()),
		Type:      protocol.MessageTypeRegister,
		Timestamp: time.Now(),
		Payload: protocol.RegisterPayload{
			ApplianceID:  c.config.Client.ApplianceID,
			Name:         c.config.Client.Name,
			Capabilities: []string{"chat"},
			Version:      "1.0.0",
		},
	}

	return c.sendMessage(msg)
}

// sendMessage sends a message to the server
func (c *BridgeClient) sendMessage(msg *protocol.Message) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.connected || c.conn == nil {
		return fmt.Errorf("not connected")
	}

	return c.conn.WriteJSON(msg)
}

// SendResponse sends a response message to the server
func (c *BridgeClient) SendResponse(requestID string, resp *protocol.InferenceResponse) error {
	msg := &protocol.Message{
		ID:        requestID,
		Type:      protocol.MessageTypeInferenceResponse,
		Timestamp: time.Now(),
		Payload:   resp,
	}

	return c.sendMessage(msg)
}

// SendMessage sends a generic message to the server
func (c *BridgeClient) SendMessage(msg *protocol.Message) error {
	return c.sendMessage(msg)
}

// handleMessages reads and handles messages from the server
func (c *BridgeClient) handleMessages() {
	defer func() {
		c.Disconnect()
		select {
		case c.stopCh <- struct{}{}:
		default:
		}
	}()

	for {
		c.mu.Lock()
		conn := c.conn
		connected := c.connected
		c.mu.Unlock()

		if !connected || conn == nil {
			return
		}

		var msg protocol.Message
		if err := conn.ReadJSON(&msg); err != nil {
			log.Printf("Error reading message: %v", err)
			return
		}

		// Handle message
		if c.messageHandler != nil {
			if err := c.messageHandler(&msg); err != nil {
				log.Printf("Error handling message: %v", err)
			}
		}
	}
}

// sendHeartbeats sends periodic heartbeat messages
func (c *BridgeClient) sendHeartbeats() {
	ticker := time.NewTicker(c.config.Connection.HeartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.mu.Lock()
			connected := c.connected
			c.mu.Unlock()

			if !connected {
				return
			}

			msg := &protocol.Message{
				ID:        fmt.Sprintf("hb-%d", time.Now().Unix()),
				Type:      protocol.MessageTypeHeartbeat,
				Timestamp: time.Now(),
				Payload: protocol.HeartbeatPayload{
					Status:         protocol.StatusOnline,
					Load:           0.0,
					MemoryUsed:     0.0,
					ActiveRequests: 0,
				},
			}

			if err := c.sendMessage(msg); err != nil {
				log.Printf("Failed to send heartbeat: %v", err)
				return
			}

		case <-c.stopCh:
			return
		}
	}
}
