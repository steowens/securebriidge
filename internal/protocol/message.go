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

// MessageType defines the type of message being sent
type MessageType string

const (
	MessageTypeInferenceRequest  MessageType = "inference_request"
	MessageTypeInferenceResponse MessageType = "inference_response"
	MessageTypeCompletionRequest  MessageType = "completion_request"
	MessageTypeCompletionResponse MessageType = "completion_response"
	MessageTypeEmbeddingRequest   MessageType = "embedding_request"
	MessageTypeEmbeddingResponse  MessageType = "embedding_response"
	MessageTypeModelsRequest      MessageType = "models_request"
	MessageTypeModelsResponse     MessageType = "models_response"
	MessageTypeHeartbeat         MessageType = "heartbeat"
	MessageTypeHeartbeatResponse MessageType = "heartbeat_response"
	MessageTypeHealthCheck       MessageType = "health_check"
	MessageTypeHealthResponse    MessageType = "health_response"
	MessageTypeRegister          MessageType = "register"
	MessageTypeRegisterResponse  MessageType = "register_response"
	MessageTypeError             MessageType = "error"
)

// Message is the base message structure for all communication
type Message struct {
	ID        string      `json:"id"`
	Type      MessageType `json:"type"`
	Timestamp time.Time   `json:"timestamp"`
	Payload   interface{} `json:"payload"`
}

// ErrorPayload represents an error message
type ErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
