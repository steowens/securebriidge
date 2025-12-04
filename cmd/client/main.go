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
package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/steowens/securebridge/internal/client/forwarder"
	"github.com/steowens/securebridge/internal/client/health"
	"github.com/steowens/securebridge/internal/client/websocket"
	"github.com/steowens/securebridge/internal/config"
	"github.com/steowens/securebridge/internal/protocol"
)

func main() {
	// Parse command line flags
	configPath := flag.String("config", "config/client.yaml", "Path to configuration file")
	flag.Parse()

	// Load configuration
	cfg, err := config.LoadClientConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Printf("Starting SecureBridge Client v1.0.0")
	log.Printf("Configuration loaded from %s", *configPath)
	log.Printf("Appliance ID: %s", cfg.Client.ApplianceID)
	log.Printf("Appliance Name: %s", cfg.Client.Name)

	// Create request forwarder
	fwd := forwarder.NewForwarder(cfg)

	// Create health server
	healthServer := health.NewHealthServer(fwd)

	// Start health server in background
	if cfg.Metrics.Enabled {
		go func() {
			log.Printf("Health server listening on port %d", cfg.Metrics.Port)
			if err := healthServer.Start(cfg.Metrics.Port); err != nil {
				log.Printf("Health server error: %v", err)
			}
		}()
	}

	// Declare client variable (will be assigned below)
	var client *websocket.BridgeClient

	// Create message handler
	messageHandler := func(msg *protocol.Message) error {
		switch msg.Type {
		case protocol.MessageTypeInferenceRequest:
			return handleInferenceRequest(msg, fwd, client)

		case protocol.MessageTypeCompletionRequest:
			return handleCompletionRequest(msg, fwd, client)

		case protocol.MessageTypeEmbeddingRequest:
			return handleEmbeddingRequest(msg, fwd, client)

		case protocol.MessageTypeModelsRequest:
			return handleModelsRequest(msg, fwd, client)

		case protocol.MessageTypeHealthCheck:
			return handleHealthCheck(msg, fwd, client)

		case protocol.MessageTypeRegisterResponse:
			log.Printf("Registration successful")
			healthServer.UpdateConnectionStatus(true)

		case protocol.MessageTypeHeartbeatResponse:
			healthServer.UpdateHeartbeat()

		default:
			log.Printf("Received unknown message type: %s", msg.Type)
		}

		return nil
	}

	// Create WebSocket client
	client = websocket.NewBridgeClient(cfg, messageHandler)

	// Handle shutdown gracefully
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Shutting down client...")
		client.Stop()
		os.Exit(0)
	}()

	// Run client (blocking, handles reconnection)
	log.Printf("Connecting to bridge server: %s", cfg.Client.ServerURL)
	client.Run()
}

// handleInferenceRequest handles an inference request from the server
func handleInferenceRequest(msg *protocol.Message, fwd *forwarder.Forwarder, client *websocket.BridgeClient) error {
	// Parse request payload
	payloadBytes, _ := json.Marshal(msg.Payload)
	var req protocol.InferenceRequest
	if err := json.Unmarshal(payloadBytes, &req); err != nil {
		log.Printf("Failed to parse inference request: %v", err)
		return err
	}

	log.Printf("Handling inference request for model: %s", req.Model)

	// Forward to local API
	ctx := context.Background()
	resp, err := fwd.ForwardRequest(ctx, &req)
	if err != nil {
		log.Printf("Failed to forward request: %v", err)
		resp = &protocol.InferenceResponse{
			Error: err.Error(),
		}
	}

	// Send response back to server
	if err := client.SendResponse(msg.ID, resp); err != nil {
		log.Printf("Failed to send response: %v", err)
		return err
	}

	log.Printf("Inference request completed")
	return nil
}

// handleHealthCheck handles a health check request from the server
func handleHealthCheck(msg *protocol.Message, fwd *forwarder.Forwarder, client *websocket.BridgeClient) error {
	log.Printf("Handling health check")

	// Check local API health
	ctx := context.Background()
	health, err := fwd.CheckHealth(ctx)
	if err != nil {
		log.Printf("Health check failed: %v", err)
		health = &protocol.HealthResponse{
			Status:            "unhealthy",
			LocalAPIReachable: false,
			LastError:         err.Error(),
		}
	}

	// Note: We would send a health response here, but for now just log it
	// TODO: Add a generic SendMessage method to the client for non-inference responses
	log.Printf("Health check completed: %s", health.Status)
	return nil
}

// handleCompletionRequest handles a completion request from the server
func handleCompletionRequest(msg *protocol.Message, fwd *forwarder.Forwarder, client *websocket.BridgeClient) error {
	// Parse request payload
	payloadBytes, _ := json.Marshal(msg.Payload)
	var req protocol.CompletionRequest
	if err := json.Unmarshal(payloadBytes, &req); err != nil {
		log.Printf("Failed to parse completion request: %v", err)
		return err
	}

	log.Printf("Handling completion request for model: %s", req.Model)

	// Forward to local API
	ctx := context.Background()
	resp, err := fwd.ForwardCompletionRequest(ctx, &req)
	if err != nil {
		log.Printf("Failed to forward completion request: %v", err)
		resp = &protocol.CompletionResponse{
			Error: err.Error(),
		}
	}

	// Send response back to server
	respMsg := &protocol.Message{
		ID:        msg.ID,
		Type:      protocol.MessageTypeCompletionResponse,
		Timestamp: msg.Timestamp,
		Payload:   resp,
	}

	if err := client.SendMessage(respMsg); err != nil {
		log.Printf("Failed to send completion response: %v", err)
		return err
	}

	log.Printf("Completion request completed")
	return nil
}

// handleEmbeddingRequest handles an embedding request from the server
func handleEmbeddingRequest(msg *protocol.Message, fwd *forwarder.Forwarder, client *websocket.BridgeClient) error {
	// Parse request payload
	payloadBytes, _ := json.Marshal(msg.Payload)
	var req protocol.EmbeddingRequest
	if err := json.Unmarshal(payloadBytes, &req); err != nil {
		log.Printf("Failed to parse embedding request: %v", err)
		return err
	}

	log.Printf("Handling embedding request for model: %s", req.Model)

	// Forward to local API
	ctx := context.Background()
	resp, err := fwd.ForwardEmbeddingRequest(ctx, &req)
	if err != nil {
		log.Printf("Failed to forward embedding request: %v", err)
		resp = &protocol.EmbeddingResponse{
			Error: err.Error(),
		}
	}

	// Send response back to server
	respMsg := &protocol.Message{
		ID:        msg.ID,
		Type:      protocol.MessageTypeEmbeddingResponse,
		Timestamp: msg.Timestamp,
		Payload:   resp,
	}

	if err := client.SendMessage(respMsg); err != nil {
		log.Printf("Failed to send embedding response: %v", err)
		return err
	}

	log.Printf("Embedding request completed")
	return nil
}

// handleModelsRequest handles a models list request from the server
func handleModelsRequest(msg *protocol.Message, fwd *forwarder.Forwarder, client *websocket.BridgeClient) error {
	log.Printf("Handling models list request")

	// Forward to local API
	ctx := context.Background()
	resp, err := fwd.ForwardModelsRequest(ctx)
	if err != nil {
		log.Printf("Failed to get models list: %v", err)
		resp = &protocol.ModelsResponse{
			Error: err.Error(),
		}
	}

	// Send response back to server
	respMsg := &protocol.Message{
		ID:        msg.ID,
		Type:      protocol.MessageTypeModelsResponse,
		Timestamp: msg.Timestamp,
		Payload:   resp,
	}

	if err := client.SendMessage(respMsg); err != nil {
		log.Printf("Failed to send models response: %v", err)
		return err
	}

	log.Printf("Models list request completed")
	return nil
}
