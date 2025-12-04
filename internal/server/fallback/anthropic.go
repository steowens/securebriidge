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
package fallback

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/steowens/securebridge/internal/protocol"
)

const anthropicAPIURL = "https://api.anthropic.com/v1/messages"

// AnthropicFallback provides fallback to Anthropic's Claude API
type AnthropicFallback struct {
	apiKey string
	client *http.Client
}

// NewAnthropicFallback creates a new Anthropic fallback provider
func NewAnthropicFallback(apiKey string) *AnthropicFallback {
	return &AnthropicFallback{
		apiKey: apiKey,
		client: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

// AnthropicMessage represents a message in Anthropic format
type anthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// AnthropicRequest represents a request to Anthropic API
type anthropicRequest struct {
	Model       string              `json:"model"`
	Messages    []anthropicMessage  `json:"messages"`
	MaxTokens   int                 `json:"max_tokens"`
	Temperature float64             `json:"temperature,omitempty"`
	TopP        float64             `json:"top_p,omitempty"`
	System      string              `json:"system,omitempty"`
}

// AnthropicResponse represents a response from Anthropic API
type anthropicResponse struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Role    string `json:"role"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Model        string `json:"model"`
	StopReason   string `json:"stop_reason"`
	Usage        struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

// HandleRequest handles an inference request using Anthropic's API
func (f *AnthropicFallback) HandleRequest(ctx context.Context, req *protocol.InferenceRequest) (*protocol.InferenceResponse, error) {
	// Convert OpenAI format to Anthropic format
	anthropicReq := f.convertRequest(req)

	// Marshal request
	body, err := json.Marshal(anthropicReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", anthropicAPIURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", f.apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	// Send request
	resp, err := f.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("anthropic API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	// Parse response
	var anthropicResp anthropicResponse
	if err := json.Unmarshal(respBody, &anthropicResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Convert back to OpenAI format
	return f.convertResponse(&anthropicResp), nil
}

// convertRequest converts OpenAI format to Anthropic format
func (f *AnthropicFallback) convertRequest(req *protocol.InferenceRequest) *anthropicRequest {
	anthropicReq := &anthropicRequest{
		Model:     "claude-3-5-sonnet-20241022", // Default to Claude 3.5 Sonnet
		Messages:  make([]anthropicMessage, 0),
		MaxTokens: req.MaxTokens,
	}

	if req.Temperature > 0 {
		anthropicReq.Temperature = req.Temperature
	}
	if req.TopP > 0 {
		anthropicReq.TopP = req.TopP
	}

	// Set default max tokens if not specified
	if anthropicReq.MaxTokens == 0 {
		anthropicReq.MaxTokens = 4096
	}

	// Extract system message and convert other messages
	for _, msg := range req.Messages {
		if msg.Role == "system" {
			anthropicReq.System = msg.Content
		} else {
			anthropicReq.Messages = append(anthropicReq.Messages, anthropicMessage{
				Role:    msg.Role,
				Content: msg.Content,
			})
		}
	}

	return anthropicReq
}

// convertResponse converts Anthropic response to OpenAI format
func (f *AnthropicFallback) convertResponse(resp *anthropicResponse) *protocol.InferenceResponse {
	var content string
	if len(resp.Content) > 0 {
		content = resp.Content[0].Text
	}

	return &protocol.InferenceResponse{
		ID:      resp.ID,
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   resp.Model,
		Choices: []protocol.Choice{
			{
				Index: 0,
				Message: protocol.ChatMessage{
					Role:    "assistant",
					Content: content,
				},
				FinishReason: resp.StopReason,
			},
		},
		Usage: protocol.Usage{
			PromptTokens:     resp.Usage.InputTokens,
			CompletionTokens: resp.Usage.OutputTokens,
			TotalTokens:      resp.Usage.InputTokens + resp.Usage.OutputTokens,
		},
	}
}
