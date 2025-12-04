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
	"net/http"
	"strings"
	"time"

	"github.com/steowens/securebridge/internal/config"
	"github.com/steowens/securebridge/internal/protocol"
	"github.com/steowens/securebridge/internal/server/registry"
	"github.com/steowens/securebridge/internal/server/router"
)

// Server represents the HTTP API server
type Server struct {
	config   *config.ServerConfig
	router   *router.Router
	registry *registry.ApplianceRegistry
}

// NewServer creates a new API server
func NewServer(
	cfg *config.ServerConfig,
	rtr *router.Router,
	reg *registry.ApplianceRegistry,
) *Server {
	return &Server{
		config:   cfg,
		router:   rtr,
		registry: reg,
	}
}

// HandleChatCompletions handles POST /v1/chat/completions
func (s *Server) HandleChatCompletions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Authenticate
	if !s.authenticate(r) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse request
	var req protocol.InferenceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Route request
	resp, err := s.router.RouteRequest(r.Context(), &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// HandleCompletions handles POST /v1/completions
func (s *Server) HandleCompletions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Authenticate
	if !s.authenticate(r) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse request
	var req protocol.CompletionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Route request
	resp, err := s.router.RouteCompletionRequest(r.Context(), &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// HandleEmbeddings handles POST /v1/embeddings
func (s *Server) HandleEmbeddings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Authenticate
	if !s.authenticate(r) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Parse request
	var req protocol.EmbeddingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Route request
	resp, err := s.router.RouteEmbeddingRequest(r.Context(), &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// HandleModels handles GET /v1/models
func (s *Server) HandleModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Authenticate
	if !s.authenticate(r) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Route request
	resp, err := s.router.RouteModelsRequest(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// HandleHealth handles GET /health
func (s *Server) HandleHealth(w http.ResponseWriter, r *http.Request) {
	stats := s.registry.GetStats()

	health := map[string]interface{}{
		"status":     "healthy",
		"timestamp":  time.Now().UTC(),
		"appliances": stats,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(health)
}

// HandleReady handles GET /ready
func (s *Server) HandleReady(w http.ResponseWriter, r *http.Request) {
	// Check if at least one appliance is online
	stats := s.registry.GetStats()
	online := stats["online"].(int)

	if online > 0 {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ready"))
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte("no appliances available"))
	}
}

// HandleAdminAppliances handles GET /admin/appliances
func (s *Server) HandleAdminAppliances(w http.ResponseWriter, r *http.Request) {
	// Authenticate
	if !s.authenticate(r) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	appliances := s.registry.GetAll()

	// Convert to info structs
	infos := make([]*protocol.ApplianceInfo, len(appliances))
	for i, app := range appliances {
		infos[i] = &protocol.ApplianceInfo{
			ID:            app.ID,
			Name:          app.Name,
			Status:        app.Status,
			LastHeartbeat: app.LastHeartbeat,
			Capabilities:  app.Capabilities,
			Metrics:       app.Metrics,
			ConnectedAt:   app.ConnectedAt,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(infos)
}

// authenticate checks the Authorization header for a valid API key
func (s *Server) authenticate(r *http.Request) bool {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return false
	}

	// Extract bearer token
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return false
	}

	token := parts[1]

	// Check against configured API keys
	for _, apiKey := range s.config.Auth.APIKeys {
		if apiKey.Key == token {
			return true
		}
	}

	// Check against appliance keys
	for _, appKey := range s.config.Auth.ApplianceKeys {
		if appKey.Key == token {
			return true
		}
	}

	return false
}
