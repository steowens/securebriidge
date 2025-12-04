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
package forwarder

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/steowens/securebridge/internal/config"
	"github.com/steowens/securebridge/internal/protocol"
)

// Forwarder handles forwarding requests to the local AI API
type Forwarder struct {
	config *config.ClientConfig
	client *http.Client
}

// NewForwarder creates a new request forwarder
func NewForwarder(cfg *config.ClientConfig) *Forwarder {
	return &Forwarder{
		config: cfg,
		client: &http.Client{
			Timeout: cfg.LocalAPI.Timeout,
		},
	}
}

// ForwardRequest forwards an inference request to the local AI API
func (f *Forwarder) ForwardRequest(ctx context.Context, req *protocol.InferenceRequest) (*protocol.InferenceResponse, error) {
	// Different handling based on API type
	switch f.config.LocalAPI.Type {
	case "openai", "ollama":
		return f.forwardOpenAICompatible(ctx, req)
	default:
		return f.forwardOpenAICompatible(ctx, req)
	}
}

// forwardOpenAICompatible forwards to an OpenAI-compatible API
func (f *Forwarder) forwardOpenAICompatible(ctx context.Context, req *protocol.InferenceRequest) (*protocol.InferenceResponse, error) {
	// Construct API URL
	url := fmt.Sprintf("%s/v1/chat/completions", f.config.LocalAPI.URL)

	// Marshal request
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	// Send request
	httpResp, err := f.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer httpResp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if httpResp.StatusCode != http.StatusOK {
		return &protocol.InferenceResponse{
			Error: fmt.Sprintf("API error (status %d): %s", httpResp.StatusCode, string(respBody)),
		}, nil
	}

	// Parse response
	var infResp protocol.InferenceResponse
	if err := json.Unmarshal(respBody, &infResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &infResp, nil
}

// CheckHealth checks if the local API is reachable
func (f *Forwarder) CheckHealth(ctx context.Context) (*protocol.HealthResponse, error) {
	// Try to reach the API
	url := fmt.Sprintf("%s/v1/models", f.config.LocalAPI.URL)

	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return &protocol.HealthResponse{
			Status:            "unhealthy",
			LocalAPIReachable: false,
			LastError:         err.Error(),
		}, nil
	}

	httpResp, err := f.client.Do(httpReq)
	if err != nil {
		return &protocol.HealthResponse{
			Status:            "unhealthy",
			LocalAPIReachable: false,
			LastError:         err.Error(),
		}, nil
	}
	defer httpResp.Body.Close()

	// Try to parse models response
	models := make([]string, 0)
	if httpResp.StatusCode == http.StatusOK {
		var modelsResp struct {
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}

		body, _ := io.ReadAll(httpResp.Body)
		if err := json.Unmarshal(body, &modelsResp); err == nil {
			for _, model := range modelsResp.Data {
				models = append(models, model.ID)
			}
		}
	}

	return &protocol.HealthResponse{
		Status:            "healthy",
		LocalAPIReachable: true,
		ModelLoaded:       len(models) > 0,
		ModelsAvailable:   models,
	}, nil
}

// ForwardCompletionRequest forwards a completion request to the local AI API
func (f *Forwarder) ForwardCompletionRequest(ctx context.Context, req *protocol.CompletionRequest) (*protocol.CompletionResponse, error) {
	url := fmt.Sprintf("%s/v1/completions", f.config.LocalAPI.URL)

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := f.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if httpResp.StatusCode != http.StatusOK {
		return &protocol.CompletionResponse{
			Error: fmt.Sprintf("API error (status %d): %s", httpResp.StatusCode, string(respBody)),
		}, nil
	}

	var compResp protocol.CompletionResponse
	if err := json.Unmarshal(respBody, &compResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &compResp, nil
}

// ForwardEmbeddingRequest forwards an embedding request to the local AI API
func (f *Forwarder) ForwardEmbeddingRequest(ctx context.Context, req *protocol.EmbeddingRequest) (*protocol.EmbeddingResponse, error) {
	url := fmt.Sprintf("%s/v1/embeddings", f.config.LocalAPI.URL)

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := f.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if httpResp.StatusCode != http.StatusOK {
		return &protocol.EmbeddingResponse{
			Error: fmt.Sprintf("API error (status %d): %s", httpResp.StatusCode, string(respBody)),
		}, nil
	}

	var embResp protocol.EmbeddingResponse
	if err := json.Unmarshal(respBody, &embResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &embResp, nil
}

// ForwardModelsRequest forwards a models list request to the local AI API
func (f *Forwarder) ForwardModelsRequest(ctx context.Context) (*protocol.ModelsResponse, error) {
	url := fmt.Sprintf("%s/v1/models", f.config.LocalAPI.URL)

	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpResp, err := f.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if httpResp.StatusCode != http.StatusOK {
		return &protocol.ModelsResponse{
			Error: fmt.Sprintf("API error (status %d): %s", httpResp.StatusCode, string(respBody)),
		}, nil
	}

	var modResp protocol.ModelsResponse
	if err := json.Unmarshal(respBody, &modResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &modResp, nil
}
