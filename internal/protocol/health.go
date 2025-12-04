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
package protocol

import "time"

// HeartbeatPayload contains heartbeat information from the appliance
type HeartbeatPayload struct {
	Status         ApplianceStatus `json:"status"`
	Load           float64         `json:"load"`
	MemoryUsed     float64         `json:"memory_used"`
	ActiveRequests int             `json:"active_requests"`
}

// HealthCheckPayload is sent from server to client to check health
type HealthCheckPayload struct {
	// Empty for now, can add specific checks later
}

// HealthResponse contains health information from the appliance
type HealthResponse struct {
	Status             string   `json:"status"`
	LocalAPIReachable  bool     `json:"local_api_reachable"`
	ModelLoaded        bool     `json:"model_loaded"`
	ModelsAvailable    []string `json:"models_available"`
	LastError          string   `json:"last_error,omitempty"`
}

// ApplianceStatus represents the current status of an appliance
type ApplianceStatus string

const (
	StatusOnline   ApplianceStatus = "online"
	StatusOffline  ApplianceStatus = "offline"
	StatusDegraded ApplianceStatus = "degraded"
)

// RegisterPayload contains information sent when appliance registers
type RegisterPayload struct {
	ApplianceID  string   `json:"appliance_id"`
	Name         string   `json:"name"`
	Capabilities []string `json:"capabilities"`
	Version      string   `json:"version"`
}

// RegisterResponse is sent back when appliance successfully registers
type RegisterResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	ServerTime time.Time `json:"server_time"`
}
