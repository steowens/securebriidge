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
package registry

import (
	"errors"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/steowens/securebridge/internal/protocol"
)

var (
	ErrApplianceNotFound = errors.New("appliance not found")
	ErrNoHealthyAppliances = errors.New("no healthy appliances available")
)

// Appliance represents a connected appliance
type Appliance struct {
	ID            string
	Name          string
	Connection    *websocket.Conn
	Status        protocol.ApplianceStatus
	LastHeartbeat time.Time
	Capabilities  []string
	Metrics       *protocol.ApplianceMetrics
	ConnectedAt   time.Time
	mu            sync.Mutex
}

// UpdateHeartbeat updates the last heartbeat time
func (a *Appliance) UpdateHeartbeat() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.LastHeartbeat = time.Now()
}

// UpdateStatus updates the appliance status
func (a *Appliance) UpdateStatus(status protocol.ApplianceStatus) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Status = status
}

// IsHealthy returns true if the appliance is considered healthy
func (a *Appliance) IsHealthy(timeout time.Duration) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.Status == protocol.StatusOnline &&
		time.Since(a.LastHeartbeat) < timeout
}

// ApplianceRegistry manages connected appliances
type ApplianceRegistry struct {
	mu                sync.RWMutex
	appliances        map[string]*Appliance
	heartbeatTimeout  time.Duration
}

// NewApplianceRegistry creates a new appliance registry
func NewApplianceRegistry(heartbeatTimeout time.Duration) *ApplianceRegistry {
	return &ApplianceRegistry{
		appliances:       make(map[string]*Appliance),
		heartbeatTimeout: heartbeatTimeout,
	}
}

// Register adds a new appliance to the registry
func (r *ApplianceRegistry) Register(id, name string, conn *websocket.Conn, capabilities []string) *Appliance {
	r.mu.Lock()
	defer r.mu.Unlock()

	appliance := &Appliance{
		ID:            id,
		Name:          name,
		Connection:    conn,
		Status:        protocol.StatusOnline,
		LastHeartbeat: time.Now(),
		Capabilities:  capabilities,
		Metrics: &protocol.ApplianceMetrics{
			RequestsHandled: 0,
			RequestsFailed:  0,
		},
		ConnectedAt:   time.Now(),
	}

	r.appliances[id] = appliance
	return appliance
}

// Unregister removes an appliance from the registry
func (r *ApplianceRegistry) Unregister(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.appliances, id)
}

// Get retrieves an appliance by ID
func (r *ApplianceRegistry) Get(id string) (*Appliance, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	appliance, exists := r.appliances[id]
	if !exists {
		return nil, ErrApplianceNotFound
	}
	return appliance, nil
}

// GetAll returns all registered appliances
func (r *ApplianceRegistry) GetAll() []*Appliance {
	r.mu.RLock()
	defer r.mu.RUnlock()

	appliances := make([]*Appliance, 0, len(r.appliances))
	for _, appliance := range r.appliances {
		appliances = append(appliances, appliance)
	}
	return appliances
}

// GetHealthy returns all healthy appliances
func (r *ApplianceRegistry) GetHealthy() []*Appliance {
	r.mu.RLock()
	defer r.mu.RUnlock()

	healthy := make([]*Appliance, 0)
	for _, appliance := range r.appliances {
		if appliance.IsHealthy(r.heartbeatTimeout * 2) {
			healthy = append(healthy, appliance)
		}
	}
	return healthy
}

// GetStats returns statistics about the registry
func (r *ApplianceRegistry) GetStats() map[string]interface{} {
	r.mu.RLock()
	defer r.mu.RUnlock()

	stats := map[string]interface{}{
		"total":   len(r.appliances),
		"online":  0,
		"offline": 0,
	}

	for _, appliance := range r.appliances {
		if appliance.IsHealthy(r.heartbeatTimeout * 2) {
			stats["online"] = stats["online"].(int) + 1
		} else {
			stats["offline"] = stats["offline"].(int) + 1
		}
	}

	return stats
}

// CleanupStale removes appliances that haven't sent a heartbeat in a while
func (r *ApplianceRegistry) CleanupStale() {
	r.mu.Lock()
	defer r.mu.Unlock()

	staleTimeout := r.heartbeatTimeout * 3
	for id, appliance := range r.appliances {
		if time.Since(appliance.LastHeartbeat) > staleTimeout {
			appliance.Connection.Close()
			delete(r.appliances, id)
		}
	}
}
