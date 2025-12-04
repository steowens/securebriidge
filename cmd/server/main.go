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
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/steowens/securebridge/internal/config"
	"github.com/steowens/securebridge/internal/server/api"
	"github.com/steowens/securebridge/internal/server/fallback"
	"github.com/steowens/securebridge/internal/server/registry"
	"github.com/steowens/securebridge/internal/server/router"
)

func main() {
	// Parse command line flags
	configPath := flag.String("config", "config/server.yaml", "Path to configuration file")
	flag.Parse()

	// Load configuration
	cfg, err := config.LoadServerConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Printf("Starting SecureBridge Server v1.0.0")
	log.Printf("Configuration loaded from %s", *configPath)

	// Create appliance registry
	reg := registry.NewApplianceRegistry(cfg.Routing.HealthCheckInterval)

	// Create fallback provider if enabled
	var fb fallback.FallbackProvider
	if cfg.Fallback.Enabled {
		switch cfg.Fallback.Provider {
		case "anthropic":
			fb = fallback.NewAnthropicFallback(cfg.Fallback.APIKey)
			log.Printf("Fallback provider enabled: Anthropic")
		default:
			log.Printf("Unknown fallback provider: %s, fallback disabled", cfg.Fallback.Provider)
		}
	}

	// Create request router
	rtr := router.NewRouter(
		reg,
		fb,
		router.RoutingStrategy(cfg.Routing.Strategy),
		cfg.Routing.RequestTimeout,
	)

	// Create API server
	apiServer := api.NewServer(cfg, rtr, reg)

	// Create WebSocket handler
	wsHandler := api.NewWebSocketHandler(reg, rtr, cfg)

	// Set up HTTP routes
	mux := http.NewServeMux()

	// OpenAI-compatible API endpoints
	mux.HandleFunc("/v1/chat/completions", apiServer.HandleChatCompletions)
	mux.HandleFunc("/v1/completions", apiServer.HandleCompletions)
	mux.HandleFunc("/v1/embeddings", apiServer.HandleEmbeddings)
	mux.HandleFunc("/v1/models", apiServer.HandleModels)

	// Health & status endpoints
	mux.HandleFunc("/health", apiServer.HandleHealth)
	mux.HandleFunc("/ready", apiServer.HandleReady)

	// Admin endpoints
	mux.HandleFunc("/admin/appliances", apiServer.HandleAdminAppliances)

	// WebSocket endpoint for appliances
	mux.HandleFunc("/appliance/connect", wsHandler.HandleConnection)

	// Create HTTP server
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 90 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start cleanup goroutine
	go func() {
		ticker := time.NewTicker(cfg.Routing.HealthCheckInterval)
		defer ticker.Stop()
		for range ticker.C {
			reg.CleanupStale()
		}
	}()

	// Start server in goroutine
	go func() {
		log.Printf("Server listening on %s", addr)
		if cfg.Server.TLS.Enabled {
			log.Printf("TLS enabled (cert: %s, key: %s)", cfg.Server.TLS.Cert, cfg.Server.TLS.Key)
			if err := srv.ListenAndServeTLS(cfg.Server.TLS.Cert, cfg.Server.TLS.Key); err != nil && err != http.ErrServerClosed {
				log.Fatalf("Server error: %v", err)
			}
		} else {
			log.Printf("WARNING: TLS disabled, running in HTTP mode")
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("Server error: %v", err)
			}
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}

	log.Println("Server stopped")
}
