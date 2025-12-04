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
package health

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/steowens/securebridge/internal/client/forwarder"
)

// HealthServer provides health check endpoints for the client
type HealthServer struct {
	forwarder       *forwarder.Forwarder
	connected       bool
	lastHeartbeat   time.Time
	mu              sync.RWMutex
}

// NewHealthServer creates a new health server
func NewHealthServer(fwd *forwarder.Forwarder) *HealthServer {
	return &HealthServer{
		forwarder: fwd,
	}
}

// UpdateConnectionStatus updates the connection status
func (h *HealthServer) UpdateConnectionStatus(connected bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.connected = connected
	if connected {
		h.lastHeartbeat = time.Now()
	}
}

// UpdateHeartbeat updates the last heartbeat time
func (h *HealthServer) UpdateHeartbeat() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.lastHeartbeat = time.Now()
}

// HandleHealth handles GET /health
func (h *HealthServer) HandleHealth(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	connected := h.connected
	lastHB := h.lastHeartbeat
	h.mu.RUnlock()

	// Check local API health
	ctx := r.Context()
	localHealth, _ := h.forwarder.CheckHealth(ctx)

	health := map[string]interface{}{
		"status":         "healthy",
		"connected":      connected,
		"last_heartbeat": lastHB,
		"local_api":      localHealth,
	}

	if !connected {
		health["status"] = "degraded"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(health)
}

// Start starts the health check HTTP server
func (h *HealthServer) Start(port int) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.HandleHealth)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: mux,
	}

	return srv.ListenAndServe()
}
