# SecureBridge - Secure Remote Access to On-Premise AI/Compute

## Project Overview

### Purpose
SecureBridge is an open-source infrastructure project that enables secure remote access to on-premise AI models and compute resources. It allows you to expose local services (like Ollama, local LLMs, or other APIs) through a cloud-based bridge without exposing your local network or sending sensitive data to external services.

### Problem Statement
- **Cost**: Cloud AI API costs are expensive at scale ($0.002-$0.03 per 1K tokens)
- **Privacy**: Sending sensitive data to third-party AI services creates compliance issues
- **Control**: Dependence on external AI service availability and rate limits
- **Lock-in**: Tied to specific AI providers and their pricing/policy changes

### Solution
A lightweight bridge architecture that:
- Maintains persistent connection from on-premise to cloud (firewall-friendly)
- Routes external API requests to local compute resources
- Exposes OpenAI-compatible API for easy integration
- Keeps sensitive data on-premise (never transits through bridge)
- Provides fallback to cloud APIs when local resources unavailable

### Use Cases
- **Self-hosting AI chat**: Run your own AI models while providing public API access
- **Cost optimization**: Use local GPU for bulk inference, cloud APIs for overflow
- **Data privacy**: Process sensitive documents locally while maintaining external integrations
- **Development**: Test AI applications against local models before production deployment
- **Edge AI**: Deploy AI capabilities at edge locations with central management

---

## Architecture

### High-Level Design

```
┌─────────────────────────────────────────────────────────────┐
│                  External Clients                            │
│         (Web apps, Mobile apps, API consumers)              │
└──────────────────────┬──────────────────────────────────────┘
                       │
                       │ HTTPS/REST
                       │
                       ▼
┌─────────────────────────────────────────────────────────────┐
│              SecureBridge Server (Cloud)                     │
│              ┌─────────────────────────────┐                │
│              │   HTTP/REST API             │                │
│              │   OpenAI-compatible         │                │
│              ├─────────────────────────────┤                │
│              │   Request Router            │                │
│              │   - Load balancing          │                │
│              │   - Health checking         │                │
│              │   - Fallback logic          │                │
│              ├─────────────────────────────┤                │
│              │   WebSocket Server          │                │
│              │   - Appliance registry      │                │
│              │   - Connection management   │                │
│              └─────────────────────────────┘                │
└──────────────────────┬──────────────────────────────────────┘
                       │
                       │ WebSocket (outbound from local)
                       │
                       ▼
┌─────────────────────────────────────────────────────────────┐
│           SecureBridge Client (On-Premise)                   │
│              ┌─────────────────────────────┐                │
│              │   WebSocket Client          │                │
│              │   - Persistent connection   │                │
│              │   - Reconnection logic      │                │
│              │   - Heartbeat monitoring    │                │
│              ├─────────────────────────────┤                │
│              │   Request Forwarder         │                │
│              │   - Local API proxy         │                │
│              │   - Response handling       │                │
│              └─────────────────────────────┘                │
└──────────────────────┬──────────────────────────────────────┘
                       │
                       │ HTTP (local network only)
                       │
                       ▼
┌─────────────────────────────────────────────────────────────┐
│              Local AI Service                                │
│              - Ollama                                        │
│              - vLLM                                          │
│              - text-generation-inference                    │
│              - Any OpenAI-compatible API                    │
└─────────────────────────────────────────────────────────────┘
```

### Key Design Principles

1. **Outbound-Only Connections**: Client initiates WebSocket connection to server (firewall-friendly)
2. **Stateless Server**: Bridge server holds no persistent state, scales horizontally
3. **Data Privacy**: Inference requests/responses only flow through bridge, training data stays local
4. **API Compatibility**: Exposes OpenAI-compatible API for easy integration
5. **Graceful Degradation**: Falls back to cloud APIs if local resources unavailable
6. **Observable**: Comprehensive logging, metrics, health checks

---

## Technical Specifications

### Bridge Server (Cloud Component)

**Technology**: Go
**Deployment**: Single binary, container-friendly, horizontal scaling

#### API Endpoints

```
# OpenAI-Compatible Chat API
POST   /v1/chat/completions
POST   /v1/completions
POST   /v1/embeddings

# Health & Status
GET    /health
GET    /ready
GET    /metrics

# Appliance Management (authenticated)
POST   /admin/appliance/register
DELETE /admin/appliance/{id}
GET    /admin/appliances
```

#### Configuration

```yaml
server:
  port: 8080
  tls:
    enabled: true
    cert: /path/to/cert.pem
    key: /path/to/key.pem
  
auth:
  api_keys:
    - key: "client-key-1"
      name: "Web Application"
      rate_limit: 100  # requests per minute
  appliance_keys:
    - key: "appliance-key-1"
      name: "Local GPU Box"
      
fallback:
  enabled: true
  provider: "anthropic"  # or "openai"
  api_key: "${ANTHROPIC_API_KEY}"
  trigger: "appliance_unavailable"  # or "high_latency", "always"

routing:
  strategy: "round_robin"  # or "least_connections", "random"
  health_check_interval: 30s
  request_timeout: 60s

logging:
  level: "info"
  format: "json"
  
metrics:
  enabled: true
  port: 9090
  path: "/metrics"
```

#### Core Functionality

**Appliance Registry**:
```go
type ApplianceRegistry struct {
    mu         sync.RWMutex
    appliances map[string]*Appliance
}

type Appliance struct {
    ID            string
    Name          string
    Connection    *websocket.Conn
    Status        ApplianceStatus
    LastHeartbeat time.Time
    Capabilities  []string
    Metrics       *ApplianceMetrics
}

type ApplianceStatus string
const (
    StatusOnline     ApplianceStatus = "online"
    StatusOffline    ApplianceStatus = "offline"
    StatusDegraded   ApplianceStatus = "degraded"
)
```

**Request Router**:
```go
type Router struct {
    registry *ApplianceRegistry
    fallback FallbackProvider
    strategy RoutingStrategy
}

func (r *Router) RouteRequest(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
    // 1. Select appliance based on strategy
    appliance, err := r.selectAppliance(req)
    if err != nil {
        return r.fallback.HandleRequest(ctx, req)
    }
    
    // 2. Forward to appliance via WebSocket
    resp, err := r.forwardToAppliance(ctx, appliance, req)
    if err != nil {
        return r.fallback.HandleRequest(ctx, req)
    }
    
    return resp, nil
}
```

**Fallback Provider**:
```go
type FallbackProvider interface {
    HandleRequest(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
}

type AnthropicFallback struct {
    apiKey string
    client *anthropic.Client
}

func (f *AnthropicFallback) HandleRequest(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
    // Convert OpenAI format to Anthropic format
    // Call Claude API
    // Convert response back to OpenAI format
}
```

### Bridge Client (On-Premise Component)

**Technology**: Go
**Deployment**: Single binary, systemd service, Docker container

#### Configuration

```yaml
client:
  server_url: "wss://bridge.example.com/appliance/connect"
  api_key: "appliance-secret-key"
  appliance_id: "gpu-box-1"
  name: "Local GPU Box"
  
local_api:
  url: "http://localhost:11434"  # Ollama default
  type: "openai"  # or "ollama", "custom"
  timeout: 60s
  
connection:
  reconnect: true
  reconnect_interval: 5s
  max_reconnect_interval: 60s
  heartbeat_interval: 30s
  
logging:
  level: "info"
  format: "json"
  
metrics:
  enabled: true
  port: 9091
```

#### Core Functionality

**WebSocket Client**:
```go
type BridgeClient struct {
    config     *Config
    conn       *websocket.Conn
    localAPI   LocalAPIClient
    mu         sync.Mutex
    connected  bool
    stopCh     chan struct{}
}

func (c *BridgeClient) Connect() error {
    // Establish WebSocket connection with authentication
    // Start heartbeat goroutine
    // Start message handler goroutine
}

func (c *BridgeClient) handleMessages() {
    for {
        select {
        case <-c.stopCh:
            return
        default:
            msg, err := c.receiveMessage()
            if err != nil {
                c.reconnect()
                continue
            }
            go c.processMessage(msg)
        }
    }
}

func (c *BridgeClient) reconnect() {
    interval := c.config.ReconnectInterval
    for {
        if err := c.Connect(); err == nil {
            return
        }
        time.Sleep(interval)
        interval = min(interval*2, c.config.MaxReconnectInterval)
    }
}
```

**Request Forwarder**:
```go
func (c *BridgeClient) processMessage(msg *Message) {
    switch msg.Type {
    case MessageTypeInferenceRequest:
        resp := c.handleInferenceRequest(msg.Payload)
        c.sendResponse(msg.ID, resp)
        
    case MessageTypeHeartbeat:
        c.sendHeartbeatResponse()
        
    case MessageTypeHealthCheck:
        health := c.checkLocalAPIHealth()
        c.sendHealthResponse(health)
    }
}

func (c *BridgeClient) handleInferenceRequest(req *InferenceRequest) *InferenceResponse {
    // Forward to local API (Ollama, etc.)
    resp, err := c.localAPI.Chat(req)
    if err != nil {
        return &InferenceResponse{Error: err.Error()}
    }
    return resp
}
```

### Protocol Specification

#### Message Format

**Base Message Structure**:
```json
{
  "id": "uuid-v4",
  "type": "inference_request|inference_response|heartbeat|health_check",
  "timestamp": "2024-12-02T10:30:00Z",
  "payload": {}
}
```

**Inference Request** (Server → Client):
```json
{
  "id": "req-123",
  "type": "inference_request",
  "timestamp": "2024-12-02T10:30:00Z",
  "payload": {
    "model": "mixtral:8x7b",
    "messages": [
      {"role": "user", "content": "Hello, world!"}
    ],
    "temperature": 0.7,
    "max_tokens": 2048,
    "stream": false
  }
}
```

**Inference Response** (Client → Server):
```json
{
  "id": "req-123",
  "type": "inference_response",
  "timestamp": "2024-12-02T10:30:05Z",
  "payload": {
    "id": "chatcmpl-123",
    "object": "chat.completion",
    "created": 1701512400,
    "model": "mixtral:8x7b",
    "choices": [{
      "index": 0,
      "message": {
        "role": "assistant",
        "content": "Hello! How can I help you today?"
      },
      "finish_reason": "stop"
    }],
    "usage": {
      "prompt_tokens": 10,
      "completion_tokens": 12,
      "total_tokens": 22
    }
  }
}
```

**Heartbeat** (Bidirectional):
```json
{
  "id": "hb-456",
  "type": "heartbeat",
  "timestamp": "2024-12-02T10:30:30Z",
  "payload": {
    "status": "online",
    "load": 0.45,
    "memory_used": 0.62,
    "active_requests": 2
  }
}
```

**Health Check** (Server → Client):
```json
{
  "id": "health-789",
  "type": "health_check",
  "timestamp": "2024-12-02T10:31:00Z",
  "payload": {}
}
```

**Health Response** (Client → Server):
```json
{
  "id": "health-789",
  "type": "health_response",
  "timestamp": "2024-12-02T10:31:01Z",
  "payload": {
    "status": "healthy",
    "local_api_reachable": true,
    "model_loaded": true,
    "models_available": ["mixtral:8x7b", "qwen2.5:17b"]
  }
}
```

---

## Security

### Authentication

**API Key Authentication** (for external clients):
- Bearer token in Authorization header
- SHA-256 hashed and stored securely
- Rate limiting per key
- Revocable without server restart

**Appliance Authentication** (for bridge clients):
- Pre-shared keys registered in server config
- Included in WebSocket handshake
- Mutual TLS optional for additional security

### Transport Security

**TLS 1.3**:
- Required for all external connections
- Optional for WebSocket (can use WSS)
- Certificates from Let's Encrypt or corporate CA

**Data Protection**:
- No logging of request/response payloads (only metadata)
- Ephemeral message storage (in-memory only)
- No persistent data at bridge server

### Network Security

**Firewall-Friendly**:
- Client initiates all connections (outbound only)
- No inbound ports required on client side
- Works through corporate proxies

**Isolation**:
- Each appliance identified by unique ID
- No cross-talk between appliances
- Requests routed only to intended recipient

### Audit & Compliance

**Audit Logging**:
- Authentication attempts
- Connection establishment/termination
- Request routing decisions
- Error conditions

**Metrics** (no sensitive data):
- Request counts and latency
- Appliance health status
- Error rates
- Resource utilization

---

## Deployment

### Server Deployment Options

#### Option 1: Docker Container
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o securebridge-server ./cmd/server

FROM alpine:latest
RUN apk --no-cache add ca-certificates
COPY --from=builder /app/securebridge-server /usr/local/bin/
COPY config.yaml /etc/securebridge/config.yaml
EXPOSE 8080 9090
CMD ["securebridge-server", "-config", "/etc/securebridge/config.yaml"]
```

**Run**:
```bash
docker run -d \
  --name securebridge-server \
  -p 8080:8080 \
  -p 9090:9090 \
  -v $(pwd)/config.yaml:/etc/securebridge/config.yaml \
  -v $(pwd)/certs:/etc/securebridge/certs \
  securebridge/server:latest
```

#### Option 2: Kubernetes
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: securebridge-server
spec:
  replicas: 3
  selector:
    matchLabels:
      app: securebridge-server
  template:
    metadata:
      labels:
        app: securebridge-server
    spec:
      containers:
      - name: server
        image: securebridge/server:latest
        ports:
        - containerPort: 8080
        - containerPort: 9090
        env:
        - name: ANTHROPIC_API_KEY
          valueFrom:
            secretKeyRef:
              name: securebridge-secrets
              key: anthropic-api-key
        volumeMounts:
        - name: config
          mountPath: /etc/securebridge
      volumes:
      - name: config
        configMap:
          name: securebridge-config
---
apiVersion: v1
kind: Service
metadata:
  name: securebridge-server
spec:
  selector:
    app: securebridge-server
  ports:
  - name: http
    port: 80
    targetPort: 8080
  - name: metrics
    port: 9090
    targetPort: 9090
  type: LoadBalancer
```

#### Option 3: Binary on VPS
```bash
# Download release
wget https://github.com/yourusername/securebridge/releases/download/v1.0.0/securebridge-server-linux-amd64

# Install
sudo mv securebridge-server-linux-amd64 /usr/local/bin/securebridge-server
sudo chmod +x /usr/local/bin/securebridge-server

# Create config
sudo mkdir -p /etc/securebridge
sudo nano /etc/securebridge/config.yaml

# Create systemd service
sudo nano /etc/systemd/system/securebridge-server.service
```

**Systemd Service**:
```ini
[Unit]
Description=SecureBridge Server
After=network.target

[Service]
Type=simple
User=securebridge
ExecStart=/usr/local/bin/securebridge-server -config /etc/securebridge/config.yaml
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable securebridge-server
sudo systemctl start securebridge-server
```

### Client Deployment Options

#### Option 1: Docker Container
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o securebridge-client ./cmd/client

FROM alpine:latest
RUN apk --no-cache add ca-certificates
COPY --from=builder /app/securebridge-client /usr/local/bin/
COPY client-config.yaml /etc/securebridge/config.yaml
CMD ["securebridge-client", "-config", "/etc/securebridge/config.yaml"]
```

**Run**:
```bash
docker run -d \
  --name securebridge-client \
  --network host \
  -v $(pwd)/client-config.yaml:/etc/securebridge/config.yaml \
  securebridge/client:latest
```

#### Option 2: Systemd Service
```bash
# Install
sudo mv securebridge-client-linux-amd64 /usr/local/bin/securebridge-client
sudo chmod +x /usr/local/bin/securebridge-client

# Create config
sudo mkdir -p /etc/securebridge
sudo nano /etc/securebridge/client-config.yaml

# Create systemd service
sudo nano /etc/systemd/system/securebridge-client.service
```

**Systemd Service**:
```ini
[Unit]
Description=SecureBridge Client
After=network.target ollama.service

[Service]
Type=simple
User=securebridge
ExecStart=/usr/local/bin/securebridge-client -config /etc/securebridge/client-config.yaml
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

---

## Integration Examples

### Example 1: Chat Widget (JavaScript)

```html
<!DOCTYPE html>
<html>
<head>
    <title>SecureBridge Chat</title>
</head>
<body>
    <div id="chat">
        <div id="messages"></div>
        <input type="text" id="input" placeholder="Type a message...">
        <button onclick="sendMessage()">Send</button>
    </div>

    <script>
        const API_URL = 'https://bridge.example.com/v1/chat/completions';
        const API_KEY = 'your-api-key';

        async function sendMessage() {
            const input = document.getElementById('input');
            const message = input.value;
            input.value = '';

            // Display user message
            addMessage('user', message);

            // Call SecureBridge API
            const response = await fetch(API_URL, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${API_KEY}`
                },
                body: JSON.stringify({
                    model: 'local-17b',
                    messages: [
                        { role: 'user', content: message }
                    ],
                    temperature: 0.7,
                    max_tokens: 2048
                })
            });

            const data = await response.json();
            const reply = data.choices[0].message.content;

            // Display assistant message
            addMessage('assistant', reply);
        }

        function addMessage(role, content) {
            const messages = document.getElementById('messages');
            const div = document.createElement('div');
            div.className = role;
            div.textContent = content;
            messages.appendChild(div);
        }
    </script>
</body>
</html>
```

### Example 2: Python Client

```python
import requests

class SecureBridgeClient:
    def __init__(self, api_url, api_key):
        self.api_url = api_url
        self.api_key = api_key
        self.headers = {
            'Content-Type': 'application/json',
            'Authorization': f'Bearer {api_key}'
        }
    
    def chat(self, messages, model='local-17b', temperature=0.7, max_tokens=2048):
        response = requests.post(
            f'{self.api_url}/v1/chat/completions',
            headers=self.headers,
            json={
                'model': model,
                'messages': messages,
                'temperature': temperature,
                'max_tokens': max_tokens
            }
        )
        response.raise_for_status()
        return response.json()

# Usage
client = SecureBridgeClient(
    api_url='https://bridge.example.com',
    api_key='your-api-key'
)

result = client.chat([
    {'role': 'user', 'content': 'Hello, how are you?'}
])

print(result['choices'][0]['message']['content'])
```

### Example 3: React Component

```jsx
import React, { useState } from 'react';

const API_URL = 'https://bridge.example.com/v1/chat/completions';
const API_KEY = process.env.REACT_APP_SECUREBRIDGE_KEY;

function ChatWidget() {
    const [messages, setMessages] = useState([]);
    const [input, setInput] = useState('');
    const [loading, setLoading] = useState(false);

    const sendMessage = async () => {
        if (!input.trim()) return;

        const userMessage = { role: 'user', content: input };
        setMessages([...messages, userMessage]);
        setInput('');
        setLoading(true);

        try {
            const response = await fetch(API_URL, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${API_KEY}`
                },
                body: JSON.stringify({
                    model: 'local-17b',
                    messages: [...messages, userMessage],
                    temperature: 0.7,
                    max_tokens: 2048
                })
            });

            const data = await response.json();
            const assistantMessage = {
                role: 'assistant',
                content: data.choices[0].message.content
            };

            setMessages([...messages, userMessage, assistantMessage]);
        } catch (error) {
            console.error('Error:', error);
        } finally {
            setLoading(false);
        }
    };

    return (
        <div className="chat-widget">
            <div className="messages">
                {messages.map((msg, i) => (
                    <div key={i} className={`message ${msg.role}`}>
                        {msg.content}
                    </div>
                ))}
            </div>
            <div className="input-area">
                <input
                    value={input}
                    onChange={(e) => setInput(e.target.value)}
                    onKeyPress={(e) => e.key === 'Enter' && sendMessage()}
                    disabled={loading}
                    placeholder="Type a message..."
                />
                <button onClick={sendMessage} disabled={loading}>
                    {loading ? 'Sending...' : 'Send'}
                </button>
            </div>
        </div>
    );
}

export default ChatWidget;
```

---

## Monitoring & Operations

### Health Checks

**Server Health**:
```bash
curl https://bridge.example.com/health
```

Response:
```json
{
  "status": "healthy",
  "timestamp": "2024-12-02T10:30:00Z",
  "appliances": {
    "total": 2,
    "online": 2,
    "offline": 0
  }
}
```

**Client Health** (local only):
```bash
curl http://localhost:9091/health
```

Response:
```json
{
  "status": "healthy",
  "connected": true,
  "last_heartbeat": "2024-12-02T10:29:45Z",
  "local_api": {
    "reachable": true,
    "models": ["mixtral:8x7b", "qwen2.5:17b"]
  }
}
```

### Metrics (Prometheus Format)

**Server Metrics** (port 9090):
```
# HELP securebridge_requests_total Total number of requests
# TYPE securebridge_requests_total counter
securebridge_requests_total{method="POST",endpoint="/v1/chat/completions",status="200"} 1523

# HELP securebridge_request_duration_seconds Request duration
# TYPE securebridge_request_duration_seconds histogram
securebridge_request_duration_seconds_bucket{le="0.1"} 45
securebridge_request_duration_seconds_bucket{le="1.0"} 892
securebridge_request_duration_seconds_bucket{le="5.0"} 1498

# HELP securebridge_appliances_connected Number of connected appliances
# TYPE securebridge_appliances_connected gauge
securebridge_appliances_connected 2

# HELP securebridge_appliance_requests_total Requests routed to appliances
# TYPE securebridge_appliance_requests_total counter
securebridge_appliance_requests_total{appliance_id="gpu-box-1"} 856

# HELP securebridge_fallback_requests_total Requests handled by fallback
# TYPE securebridge_fallback_requests_total counter
securebridge_fallback_requests_total{reason="appliance_unavailable"} 12
```

### Logging

**Structured JSON Logs**:
```json
{
  "timestamp": "2024-12-02T10:30:15Z",
  "level": "info",
  "component": "router",
  "message": "Request routed to appliance",
  "request_id": "req-abc123",
  "appliance_id": "gpu-box-1",
  "latency_ms": 2341
}
```

**Log Levels**:
- `debug`: Detailed diagnostic information
- `info`: Normal operational events
- `warn`: Warning conditions (high latency, reconnections)
- `error`: Error conditions requiring attention

---

## Development Setup

### Prerequisites
- Go 1.21+
- Ollama (for local testing)
- Docker (optional)

### Clone Repository
```bash
git clone https://github.com/yourusername/securebridge.git
cd securebridge
```

### Project Structure
```
securebridge/
├── cmd/
│   ├── server/           # Server entry point
│   │   └── main.go
│   └── client/           # Client entry point
│       └── main.go
├── internal/
│   ├── server/           # Server implementation
│   │   ├── api/         # HTTP handlers
│   │   ├── router/      # Request routing
│   │   ├── registry/    # Appliance registry
│   │   └── fallback/    # Fallback providers
│   ├── client/           # Client implementation
│   │   ├── websocket/   # WebSocket client
│   │   ├── forwarder/   # Request forwarder
│   │   └── health/      # Health checks
│   ├── protocol/         # Shared protocol definitions
│   └── config/           # Configuration handling
├── pkg/
│   └── openai/          # OpenAI compatibility layer
├── examples/             # Example integrations
│   ├── javascript/
│   ├── python/
│   └── react/
├── docs/                 # Documentation
├── config/               # Example configs
│   ├── server.yaml
│   └── client.yaml
├── deployments/          # Deployment configs
│   ├── docker/
│   ├── kubernetes/
│   └── systemd/
├── go.mod
├── go.sum
├── Makefile
├── LICENSE
└── README.md
```

### Build
```bash
# Build server
make build-server

# Build client
make build-client

# Build both
make build
```

### Run Locally

**Terminal 1 - Start Ollama**:
```bash
ollama serve
ollama pull mixtral:8x7b
```

**Terminal 2 - Start Bridge Server**:
```bash
./bin/securebridge-server -config config/server.yaml
```

**Terminal 3 - Start Bridge Client**:
```bash
./bin/securebridge-client -config config/client.yaml
```

**Terminal 4 - Test**:
```bash
curl -X POST http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer test-key" \
  -d '{
    "model": "mixtral:8x7b",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'
```

### Testing
```bash
# Run unit tests
make test

# Run integration tests
make test-integration

# Run with coverage
make test-coverage
```

---

## Roadmap

### Version 1.0 (MVP)
- [x] Basic WebSocket bridge
- [x] OpenAI-compatible API
- [x] Single appliance routing
- [x] Authentication
- [x] Health checks
- [ ] Comprehensive testing
- [ ] Documentation
- [ ] Binary releases

### Version 1.1
- [ ] Multiple appliance support
- [ ] Load balancing strategies
- [ ] Fallback to cloud APIs
- [ ] TLS/mutual TLS
- [ ] Prometheus metrics
- [ ] Docker images

### Version 1.2
- [ ] Streaming responses
- [ ] Request queuing
- [ ] Rate limiting per client
- [ ] Admin dashboard
- [ ] Kubernetes deployment

### Version 2.0
- [ ] Multi-tenant support
- [ ] Advanced routing (model-based, capability-based)
- [ ] Built-in monitoring UI
- [ ] Automatic model discovery
- [ ] Cost tracking per client/appliance

---

## License

MIT License - See LICENSE file

---

## Contributing

We welcome contributions! Please see CONTRIBUTING.md for guidelines.

### Areas for Contribution
- Additional fallback providers (OpenAI, Cohere, etc.)
- Client libraries in other languages
- Deployment automation (Terraform, Ansible)
- Monitoring integrations (Grafana dashboards)
- Performance optimizations
- Documentation improvements

---

## Support

- GitHub Issues: https://github.com/yourusername/securebridge/issues
- Discussions: https://github.com/yourusername/securebridge/discussions
- Documentation: https://securebridge.dev/docs

---

## Use Case: Alaska Business Network Integration

### Objective
Add AI-powered chat to alaskabiznet.com using local GPU instead of paid APIs

### Implementation Steps

1. **Deploy Bridge Server** (DigitalOcean/Hetzner VPS)
   - Use provided Docker image or binary
   - Configure with Let's Encrypt for TLS
   - Point domain: bridge.alaskabiznet.com

2. **Configure Local Client** (Your 4090 box)
   - Install Ollama and pull models
   - Run SecureBridge client as systemd service
   - Connect to bridge server

3. **Add Chat Widget** (alaskabiznet.com)
   - Include React chat component
   - Configure to call bridge.alaskabiznet.com
   - Specialize prompts for Alaska business topics

4. **Monitor & Optimize**
   - Track usage via Prometheus
   - Tune rate limits
   - Add fallback to Claude if needed

### Cost Comparison

**Current** (Claude API):
- 1000 users/month × 10 messages × 2K tokens = 20M tokens
- 20M × $0.003 = $60/month

**With SecureBridge**:
- Bridge server: $10/month (small VPS)
- Local inference: $5/month electricity
- Total: $15/month (75% savings)

**At scale** (10K users):
- Claude API: $600/month
- SecureBridge: $15/month (96% savings)

---

## FAQ

**Q: Is this production-ready?**
A: Version 1.0 will be production-ready for single-appliance deployments. Multi-appliance and advanced features come in later versions.

**Q: What models can I use?**
A: Any OpenAI-compatible API: Ollama, vLLM, text-generation-inference, etc. Tested with Mixtral, LLaMA, Qwen families.

**Q: Does it support streaming?**
A: Streaming support planned for v1.1. Currently supports non-streaming completions.

**Q: Can I run multiple clients behind one server?**
A: Yes, v1.1 adds multi-appliance support with load balancing.

**Q: What about authentication?**
A: API key authentication for clients, pre-shared keys for appliances. OAuth planned for v2.0.

**Q: How do I scale this?**
A: Bridge server is stateless and scales horizontally. Add more appliances for compute capacity, more server instances for request throughput.

**Q: What if my local box goes down?**
A: Configure fallback to Claude/OpenAI API. Requests automatically route to cloud during downtime.

---

## Document Version
**Version**: 1.0  
**Date**: December 2024  
**Status**: Initial specification for open source project  
**Next Review**: After MVP implementation