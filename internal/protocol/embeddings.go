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

// EmbeddingRequest represents a request for text embeddings
type EmbeddingRequest struct {
	Model     string      `json:"model"`
	Input     interface{} `json:"input"` // Can be string or []string
	RequestID string      `json:"request_id,omitempty"`
}

// EmbeddingResponse represents the response from embeddings
type EmbeddingResponse struct {
	Object string            `json:"object"`
	Data   []EmbeddingData   `json:"data"`
	Model  string            `json:"model"`
	Usage  EmbeddingUsage    `json:"usage"`
	Error  string            `json:"error,omitempty"`
}

// EmbeddingData represents a single embedding
type EmbeddingData struct {
	Object    string    `json:"object"`
	Embedding []float64 `json:"embedding"`
	Index     int       `json:"index"`
}

// EmbeddingUsage represents token usage for embeddings
type EmbeddingUsage struct {
	PromptTokens int `json:"prompt_tokens"`
	TotalTokens  int `json:"total_tokens"`
}
