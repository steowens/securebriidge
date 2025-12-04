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
package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/steowens/securebridge/internal/config"
	"github.com/steowens/securebridge/internal/protocol"
	"github.com/steowens/securebridge/internal/server/registry"
	"github.com/steowens/securebridge/internal/server/router"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for now
	},
}

// WebSocketHandler handles WebSocket connections from appliances
type WebSocketHandler struct {
	registry *registry.ApplianceRegistry
	router   *router.Router
	config   *config.ServerConfig
}

// NewWebSocketHandler creates a new WebSocket handler
func NewWebSocketHandler(
	reg *registry.ApplianceRegistry,
	rtr *router.Router,
	cfg *config.ServerConfig,
) *WebSocketHandler {
	return &WebSocketHandler{
		registry: reg,
		router:   rtr,
		config:   cfg,
	}
}

// HandleConnection handles a WebSocket connection from an appliance
func (h *WebSocketHandler) HandleConnection(w http.ResponseWriter, r *http.Request) {
	// Authenticate appliance
	apiKey := r.URL.Query().Get("api_key")
	if !h.authenticateAppliance(apiKey) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Upgrade connection
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Failed to upgrade connection: %v", err)
		return
	}

	// Handle the connection
	h.handleAppliance(conn)
}

// authenticateAppliance checks if the provided API key is valid
func (h *WebSocketHandler) authenticateAppliance(apiKey string) bool {
	for _, key := range h.config.Auth.ApplianceKeys {
		if key.Key == apiKey {
			return true
		}
	}
	return false
}

// handleAppliance handles a connected appliance
func (h *WebSocketHandler) handleAppliance(conn *websocket.Conn) {
	defer conn.Close()

	var appliance *registry.Appliance

	// Set up ping/pong handler
	conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	// Start ping ticker
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	go func() {
		for range ticker.C {
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}()

	// Read messages from appliance
	for {
		var msg protocol.Message
		if err := conn.ReadJSON(&msg); err != nil {
			if appliance != nil {
				h.registry.Unregister(appliance.ID)
			}
			log.Printf("Error reading message: %v", err)
			return
		}

		// Handle message based on type
		switch msg.Type {
		case protocol.MessageTypeRegister:
			appliance = h.handleRegister(conn, &msg)

		case protocol.MessageTypeHeartbeat:
			if appliance != nil {
				h.handleHeartbeat(appliance, &msg)
			}

		case protocol.MessageTypeInferenceResponse:
			h.handleInferenceResponse(&msg)

		case protocol.MessageTypeCompletionResponse:
			h.handleCompletionResponse(&msg)

		case protocol.MessageTypeEmbeddingResponse:
			h.handleEmbeddingResponse(&msg)

		case protocol.MessageTypeModelsResponse:
			h.handleModelsResponse(&msg)

		case protocol.MessageTypeHealthResponse:
			// Log health response
			log.Printf("Health response from appliance: %+v", msg.Payload)

		default:
			log.Printf("Unknown message type: %s", msg.Type)
		}
	}
}

// handleRegister handles appliance registration
func (h *WebSocketHandler) handleRegister(conn *websocket.Conn, msg *protocol.Message) *registry.Appliance {
	// Parse registration payload
	payloadBytes, _ := json.Marshal(msg.Payload)
	var regPayload protocol.RegisterPayload
	if err := json.Unmarshal(payloadBytes, &regPayload); err != nil {
		log.Printf("Failed to parse register payload: %v", err)
		return nil
	}

	// Register appliance
	appliance := h.registry.Register(
		regPayload.ApplianceID,
		regPayload.Name,
		conn,
		regPayload.Capabilities,
	)

	log.Printf("Appliance registered: %s (%s)", appliance.Name, appliance.ID)

	// Send registration response
	resp := &protocol.Message{
		ID:        msg.ID,
		Type:      protocol.MessageTypeRegisterResponse,
		Timestamp: time.Now(),
		Payload: protocol.RegisterResponse{
			Success:    true,
			Message:    "Registration successful",
			ServerTime: time.Now(),
		},
	}

	if err := conn.WriteJSON(resp); err != nil {
		log.Printf("Failed to send register response: %v", err)
	}

	return appliance
}

// handleHeartbeat handles heartbeat messages
func (h *WebSocketHandler) handleHeartbeat(appliance *registry.Appliance, msg *protocol.Message) {
	appliance.UpdateHeartbeat()

	// Parse heartbeat payload
	payloadBytes, _ := json.Marshal(msg.Payload)
	var hbPayload protocol.HeartbeatPayload
	if err := json.Unmarshal(payloadBytes, &hbPayload); err == nil {
		appliance.UpdateStatus(hbPayload.Status)
	}

	// Send heartbeat response
	resp := &protocol.Message{
		ID:        msg.ID,
		Type:      protocol.MessageTypeHeartbeatResponse,
		Timestamp: time.Now(),
		Payload:   map[string]interface{}{"status": "ok"},
	}

	appliance.Connection.WriteJSON(resp)
}

// handleInferenceResponse handles inference responses from appliances
func (h *WebSocketHandler) handleInferenceResponse(msg *protocol.Message) {
	// Parse inference response payload
	payloadBytes, _ := json.Marshal(msg.Payload)
	var infResp protocol.InferenceResponse
	if err := json.Unmarshal(payloadBytes, &infResp); err != nil {
		log.Printf("Failed to parse inference response: %v", err)
		return
	}

	// Forward to router
	h.router.HandleResponse(msg.ID, &infResp)
}

// handleCompletionResponse handles completion responses from appliances
func (h *WebSocketHandler) handleCompletionResponse(msg *protocol.Message) {
	payloadBytes, _ := json.Marshal(msg.Payload)
	var compResp protocol.CompletionResponse
	if err := json.Unmarshal(payloadBytes, &compResp); err != nil {
		log.Printf("Failed to parse completion response: %v", err)
		return
	}

	h.router.HandleCompletionResponse(msg.ID, &compResp)
}

// handleEmbeddingResponse handles embedding responses from appliances
func (h *WebSocketHandler) handleEmbeddingResponse(msg *protocol.Message) {
	payloadBytes, _ := json.Marshal(msg.Payload)
	var embResp protocol.EmbeddingResponse
	if err := json.Unmarshal(payloadBytes, &embResp); err != nil {
		log.Printf("Failed to parse embedding response: %v", err)
		return
	}

	h.router.HandleEmbeddingResponse(msg.ID, &embResp)
}

// handleModelsResponse handles models list responses from appliances
func (h *WebSocketHandler) handleModelsResponse(msg *protocol.Message) {
	payloadBytes, _ := json.Marshal(msg.Payload)
	var modResp protocol.ModelsResponse
	if err := json.Unmarshal(payloadBytes, &modResp); err != nil {
		log.Printf("Failed to parse models response: %v", err)
		return
	}

	h.router.HandleModelsResponse(msg.ID, &modResp)
}
