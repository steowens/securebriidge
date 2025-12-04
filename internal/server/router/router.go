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
package router

import (
	"context"
	"errors"
	"math/rand"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/steowens/securebridge/internal/protocol"
	"github.com/steowens/securebridge/internal/server/fallback"
	"github.com/steowens/securebridge/internal/server/registry"
)

var (
	ErrNoHealthyAppliances = errors.New("no healthy appliances available")
	ErrRequestTimeout      = errors.New("request timeout")
)

// RoutingStrategy defines how requests are routed to appliances
type RoutingStrategy string

const (
	StrategyRoundRobin       RoutingStrategy = "round_robin"
	StrategyLeastConnections RoutingStrategy = "least_connections"
	StrategyRandom           RoutingStrategy = "random"
)

// Router handles routing of inference requests to appliances
type Router struct {
	registry           *registry.ApplianceRegistry
	fallback           fallback.FallbackProvider
	strategy           RoutingStrategy
	requestTimeout     time.Duration
	rrIndex            int
	rrMu               sync.Mutex
	pendingReqs        map[string]chan *protocol.InferenceResponse
	pendingCompletions map[string]chan *protocol.CompletionResponse
	pendingEmbeddings  map[string]chan *protocol.EmbeddingResponse
	pendingModels      map[string]chan *protocol.ModelsResponse
	pendingMu          sync.RWMutex
}

// NewRouter creates a new request router
func NewRouter(
	reg *registry.ApplianceRegistry,
	fb fallback.FallbackProvider,
	strategy RoutingStrategy,
	timeout time.Duration,
) *Router {
	return &Router{
		registry:           reg,
		fallback:           fb,
		strategy:           strategy,
		requestTimeout:     timeout,
		pendingReqs:        make(map[string]chan *protocol.InferenceResponse),
		pendingCompletions: make(map[string]chan *protocol.CompletionResponse),
		pendingEmbeddings:  make(map[string]chan *protocol.EmbeddingResponse),
		pendingModels:      make(map[string]chan *protocol.ModelsResponse),
	}
}

// RouteRequest routes an inference request to an appropriate appliance
func (r *Router) RouteRequest(ctx context.Context, req *protocol.InferenceRequest) (*protocol.InferenceResponse, error) {
	// Select an appliance based on strategy
	appliance, err := r.selectAppliance(req)
	if err != nil {
		// Fallback to cloud provider if configured
		if r.fallback != nil {
			return r.fallback.HandleRequest(ctx, req)
		}
		return nil, err
	}

	// Forward request to appliance via WebSocket
	resp, err := r.forwardToAppliance(ctx, appliance, req)
	if err != nil {
		// Update appliance metrics
		appliance.Metrics.RequestsFailed++

		// Try fallback
		if r.fallback != nil {
			return r.fallback.HandleRequest(ctx, req)
		}
		return nil, err
	}

	// Update appliance metrics
	appliance.Metrics.RequestsHandled++
	appliance.Metrics.LastRequestTime = time.Now()

	return resp, nil
}

// selectAppliance selects an appliance based on the routing strategy
func (r *Router) selectAppliance(req *protocol.InferenceRequest) (*registry.Appliance, error) {
	healthy := r.registry.GetHealthy()
	if len(healthy) == 0 {
		return nil, ErrNoHealthyAppliances
	}

	switch r.strategy {
	case StrategyRoundRobin:
		return r.roundRobin(healthy), nil
	case StrategyLeastConnections:
		return r.leastConnections(healthy), nil
	case StrategyRandom:
		return r.random(healthy), nil
	default:
		return r.roundRobin(healthy), nil
	}
}

// roundRobin selects appliances in round-robin fashion
func (r *Router) roundRobin(appliances []*registry.Appliance) *registry.Appliance {
	r.rrMu.Lock()
	defer r.rrMu.Unlock()

	if len(appliances) == 0 {
		return nil
	}

	appliance := appliances[r.rrIndex%len(appliances)]
	r.rrIndex++
	return appliance
}

// leastConnections selects the appliance with fewest active requests
func (r *Router) leastConnections(appliances []*registry.Appliance) *registry.Appliance {
	if len(appliances) == 0 {
		return nil
	}

	// For now, just return the first one
	// In a more complete implementation, we'd track active connections per appliance
	return appliances[0]
}

// random selects a random appliance
func (r *Router) random(appliances []*registry.Appliance) *registry.Appliance {
	if len(appliances) == 0 {
		return nil
	}
	return appliances[rand.Intn(len(appliances))]
}

// forwardToAppliance forwards a request to a specific appliance
func (r *Router) forwardToAppliance(
	ctx context.Context,
	appliance *registry.Appliance,
	req *protocol.InferenceRequest,
) (*protocol.InferenceResponse, error) {
	// Generate request ID if not provided
	if req.RequestID == "" {
		req.RequestID = uuid.New().String()
	}

	// Create response channel
	respCh := make(chan *protocol.InferenceResponse, 1)
	r.pendingMu.Lock()
	r.pendingReqs[req.RequestID] = respCh
	r.pendingMu.Unlock()

	defer func() {
		r.pendingMu.Lock()
		delete(r.pendingReqs, req.RequestID)
		r.pendingMu.Unlock()
		close(respCh)
	}()

	// Create message
	msg := &protocol.Message{
		ID:        req.RequestID,
		Type:      protocol.MessageTypeInferenceRequest,
		Timestamp: time.Now(),
		Payload:   req,
	}

	// Send message to appliance
	if err := appliance.Connection.WriteJSON(msg); err != nil {
		appliance.UpdateStatus(protocol.StatusDegraded)
		return nil, err
	}

	// Wait for response with timeout
	select {
	case resp := <-respCh:
		return resp, nil
	case <-time.After(r.requestTimeout):
		return nil, ErrRequestTimeout
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// HandleResponse processes a response from an appliance
func (r *Router) HandleResponse(requestID string, resp *protocol.InferenceResponse) {
	r.pendingMu.RLock()
	respCh, exists := r.pendingReqs[requestID]
	r.pendingMu.RUnlock()

	if exists {
		select {
		case respCh <- resp:
		default:
			// Channel full or closed, ignore
		}
	}
}

// RouteCompletionRequest routes a completion request to an appropriate appliance
func (r *Router) RouteCompletionRequest(ctx context.Context, req *protocol.CompletionRequest) (*protocol.CompletionResponse, error) {
	// Select an appliance based on strategy
	appliance, err := r.selectApplianceGeneric()
	if err != nil {
		return nil, err
	}

	// Forward request to appliance via WebSocket
	resp, err := r.forwardCompletionToAppliance(ctx, appliance, req)
	if err != nil {
		appliance.Metrics.RequestsFailed++
		return nil, err
	}

	appliance.Metrics.RequestsHandled++
	appliance.Metrics.LastRequestTime = time.Now()

	return resp, nil
}

// forwardCompletionToAppliance forwards a completion request to a specific appliance
func (r *Router) forwardCompletionToAppliance(
	ctx context.Context,
	appliance *registry.Appliance,
	req *protocol.CompletionRequest,
) (*protocol.CompletionResponse, error) {
	if req.RequestID == "" {
		req.RequestID = uuid.New().String()
	}

	respCh := make(chan *protocol.CompletionResponse, 1)
	r.pendingMu.Lock()
	r.pendingCompletions[req.RequestID] = respCh
	r.pendingMu.Unlock()

	defer func() {
		r.pendingMu.Lock()
		delete(r.pendingCompletions, req.RequestID)
		r.pendingMu.Unlock()
		close(respCh)
	}()

	msg := &protocol.Message{
		ID:        req.RequestID,
		Type:      protocol.MessageTypeCompletionRequest,
		Timestamp: time.Now(),
		Payload:   req,
	}

	if err := appliance.Connection.WriteJSON(msg); err != nil {
		appliance.UpdateStatus(protocol.StatusDegraded)
		return nil, err
	}

	select {
	case resp := <-respCh:
		return resp, nil
	case <-time.After(r.requestTimeout):
		return nil, ErrRequestTimeout
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// HandleCompletionResponse processes a completion response from an appliance
func (r *Router) HandleCompletionResponse(requestID string, resp *protocol.CompletionResponse) {
	r.pendingMu.RLock()
	respCh, exists := r.pendingCompletions[requestID]
	r.pendingMu.RUnlock()

	if exists {
		select {
		case respCh <- resp:
		default:
		}
	}
}

// RouteEmbeddingRequest routes an embedding request to an appropriate appliance
func (r *Router) RouteEmbeddingRequest(ctx context.Context, req *protocol.EmbeddingRequest) (*protocol.EmbeddingResponse, error) {
	appliance, err := r.selectApplianceGeneric()
	if err != nil {
		return nil, err
	}

	resp, err := r.forwardEmbeddingToAppliance(ctx, appliance, req)
	if err != nil {
		appliance.Metrics.RequestsFailed++
		return nil, err
	}

	appliance.Metrics.RequestsHandled++
	appliance.Metrics.LastRequestTime = time.Now()

	return resp, nil
}

// forwardEmbeddingToAppliance forwards an embedding request to a specific appliance
func (r *Router) forwardEmbeddingToAppliance(
	ctx context.Context,
	appliance *registry.Appliance,
	req *protocol.EmbeddingRequest,
) (*protocol.EmbeddingResponse, error) {
	if req.RequestID == "" {
		req.RequestID = uuid.New().String()
	}

	respCh := make(chan *protocol.EmbeddingResponse, 1)
	r.pendingMu.Lock()
	r.pendingEmbeddings[req.RequestID] = respCh
	r.pendingMu.Unlock()

	defer func() {
		r.pendingMu.Lock()
		delete(r.pendingEmbeddings, req.RequestID)
		r.pendingMu.Unlock()
		close(respCh)
	}()

	msg := &protocol.Message{
		ID:        req.RequestID,
		Type:      protocol.MessageTypeEmbeddingRequest,
		Timestamp: time.Now(),
		Payload:   req,
	}

	if err := appliance.Connection.WriteJSON(msg); err != nil {
		appliance.UpdateStatus(protocol.StatusDegraded)
		return nil, err
	}

	select {
	case resp := <-respCh:
		return resp, nil
	case <-time.After(r.requestTimeout):
		return nil, ErrRequestTimeout
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// HandleEmbeddingResponse processes an embedding response from an appliance
func (r *Router) HandleEmbeddingResponse(requestID string, resp *protocol.EmbeddingResponse) {
	r.pendingMu.RLock()
	respCh, exists := r.pendingEmbeddings[requestID]
	r.pendingMu.RUnlock()

	if exists {
		select {
		case respCh <- resp:
		default:
		}
	}
}

// RouteModelsRequest routes a models list request to an appliance
func (r *Router) RouteModelsRequest(ctx context.Context) (*protocol.ModelsResponse, error) {
	appliance, err := r.selectApplianceGeneric()
	if err != nil {
		return nil, err
	}

	resp, err := r.forwardModelsToAppliance(ctx, appliance)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// forwardModelsToAppliance forwards a models request to a specific appliance
func (r *Router) forwardModelsToAppliance(
	ctx context.Context,
	appliance *registry.Appliance,
) (*protocol.ModelsResponse, error) {
	requestID := uuid.New().String()

	respCh := make(chan *protocol.ModelsResponse, 1)
	r.pendingMu.Lock()
	r.pendingModels[requestID] = respCh
	r.pendingMu.Unlock()

	defer func() {
		r.pendingMu.Lock()
		delete(r.pendingModels, requestID)
		r.pendingMu.Unlock()
		close(respCh)
	}()

	msg := &protocol.Message{
		ID:        requestID,
		Type:      protocol.MessageTypeModelsRequest,
		Timestamp: time.Now(),
		Payload:   &protocol.ModelsRequest{RequestID: requestID},
	}

	if err := appliance.Connection.WriteJSON(msg); err != nil {
		appliance.UpdateStatus(protocol.StatusDegraded)
		return nil, err
	}

	select {
	case resp := <-respCh:
		return resp, nil
	case <-time.After(r.requestTimeout):
		return nil, ErrRequestTimeout
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// HandleModelsResponse processes a models response from an appliance
func (r *Router) HandleModelsResponse(requestID string, resp *protocol.ModelsResponse) {
	r.pendingMu.RLock()
	respCh, exists := r.pendingModels[requestID]
	r.pendingMu.RUnlock()

	if exists {
		select {
		case respCh <- resp:
		default:
		}
	}
}

// selectApplianceGeneric is a helper for non-inference requests
func (r *Router) selectApplianceGeneric() (*registry.Appliance, error) {
	healthy := r.registry.GetHealthy()
	if len(healthy) == 0 {
		return nil, ErrNoHealthyAppliances
	}

	switch r.strategy {
	case StrategyRoundRobin:
		return r.roundRobin(healthy), nil
	case StrategyLeastConnections:
		return r.leastConnections(healthy), nil
	case StrategyRandom:
		return r.random(healthy), nil
	default:
		return r.roundRobin(healthy), nil
	}
}
