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

import (
	"time"
)

// ApplianceMetrics contains performance metrics for an appliance
type ApplianceMetrics struct {
	RequestsHandled  int64         `json:"requests_handled"`
	RequestsFailed   int64         `json:"requests_failed"`
	AverageLatency   time.Duration `json:"average_latency"`
	LastRequestTime  time.Time     `json:"last_request_time"`
}

// ApplianceInfo contains metadata about a connected appliance
type ApplianceInfo struct {
	ID            string           `json:"id"`
	Name          string           `json:"name"`
	Status        ApplianceStatus  `json:"status"`
	LastHeartbeat time.Time        `json:"last_heartbeat"`
	Capabilities  []string         `json:"capabilities"`
	Metrics       *ApplianceMetrics `json:"metrics,omitempty"`
	ConnectedAt   time.Time        `json:"connected_at"`
}
