# SecureBridge Deployment Guide

## Server Deployment (Cloud/VPS)

### Prerequisites
- Linux server (Ubuntu 22.04, Debian 12, or similar)
- Domain name with DNS pointing to your server
- (Optional) SSL/TLS certificate

### Installation Steps

#### 1. Create User and Directories

```bash
# Create service user
sudo useradd -r -s /bin/false securebridge

# Create directories
sudo mkdir -p /opt/securebridge
sudo mkdir -p /etc/securebridge
sudo mkdir -p /var/log/securebridge

# Set permissions
sudo chown securebridge:securebridge /opt/securebridge
sudo chown securebridge:securebridge /var/log/securebridge
```

#### 2. Install Binary

```bash
# Download or copy your built binary
sudo cp bin/securebridge-server /usr/local/bin/
sudo chmod +x /usr/local/bin/securebridge-server
```

#### 3. Create Configuration

```bash
sudo nano /etc/securebridge/server.yaml
```

Example production configuration:

```yaml
server:
  port: 8080
  tls:
    enabled: true  # Enable for production!
    cert: /etc/letsencrypt/live/yourdomain.com/fullchain.pem
    key: /etc/letsencrypt/live/yourdomain.com/privkey.pem

auth:
  api_keys:
    - key: "sk-prod-your-random-api-key-here"  # Generate strong random key
      name: "Production Client"
      rate_limit: 1000
  appliance_keys:
    - key: "app-your-random-appliance-key"  # Generate strong random key
      name: "On-Premise GPU Box"

fallback:
  enabled: true
  provider: "anthropic"
  api_key: "${ANTHROPIC_API_KEY}"  # Set via environment variable
  trigger: "appliance_unavailable"

routing:
  strategy: "round_robin"
  health_check_interval: 30s
  request_timeout: 120s

logging:
  level: "info"
  format: "json"

metrics:
  enabled: true
  port: 9090
  path: "/metrics"
```

**Generate strong keys:**
```bash
# Generate API keys
openssl rand -hex 32  # For api_keys
openssl rand -hex 32  # For appliance_keys
```

#### 4. Set Environment Variables

```bash
# Create environment file
sudo nano /etc/securebridge/server.env
```

Add:
```
ANTHROPIC_API_KEY=your-anthropic-api-key-here
```

Update systemd service to use it:
```bash
sudo nano /etc/systemd/system/securebridge-server.service
```

Add under `[Service]`:
```
EnvironmentFile=/etc/securebridge/server.env
```

#### 5. Install and Start Service

```bash
# Copy systemd service file
sudo cp deployments/systemd/securebridge-server.service /etc/systemd/system/

# Reload systemd
sudo systemctl daemon-reload

# Enable service to start on boot
sudo systemctl enable securebridge-server

# Start service
sudo systemctl start securebridge-server

# Check status
sudo systemctl status securebridge-server

# View logs
sudo journalctl -u securebridge-server -f
```

#### 6. Configure Firewall

```bash
# Allow HTTP/HTTPS (if using reverse proxy)
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp

# Or allow SecureBridge port directly
sudo ufw allow 8080/tcp

# Allow metrics port (restrict to monitoring IPs)
sudo ufw allow from YOUR_MONITORING_IP to any port 9090
```

#### 7. (Recommended) Set Up Reverse Proxy with Nginx

```bash
sudo apt install nginx certbot python3-certbot-nginx

# Create nginx config
sudo nano /etc/nginx/sites-available/securebridge
```

```nginx
server {
    listen 80;
    server_name bridge.yourdomain.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        # WebSocket settings
        proxy_read_timeout 86400;
        proxy_send_timeout 86400;
    }
}
```

```bash
# Enable site
sudo ln -s /etc/nginx/sites-available/securebridge /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx

# Get SSL certificate
sudo certbot --nginx -d bridge.yourdomain.com
```

---

## Client Deployment (On-Premise)

### Prerequisites
- Linux machine with local AI service (Ollama, vLLM, etc.)
- Network access to your bridge server
- Local AI service running

### Installation Steps

#### 1. Set Up Local AI Service (Ollama Example)

```bash
# Install Ollama
curl -fsSL https://ollama.com/install.sh | sh

# Pull a model
ollama pull mixtral:8x7b
# or
ollama pull qwen2.5:7b

# Verify it's running
curl http://localhost:11434/api/tags
```

#### 2. Install SecureBridge Client

```bash
# Create user and directories
sudo useradd -r -s /bin/false securebridge
sudo mkdir -p /opt/securebridge
sudo mkdir -p /etc/securebridge
sudo mkdir -p /var/log/securebridge
sudo chown securebridge:securebridge /opt/securebridge
sudo chown securebridge:securebridge /var/log/securebridge

# Install binary
sudo cp bin/securebridge-client /usr/local/bin/
sudo chmod +x /usr/local/bin/securebridge-client
```

#### 3. Create Configuration

```bash
sudo nano /etc/securebridge/client.yaml
```

**For Ollama:**
```yaml
client:
  server_url: "wss://bridge.yourdomain.com/appliance/connect"  # Use wss:// for TLS
  api_key: "app-your-random-appliance-key"  # Must match server config
  appliance_id: "gpu-box-001"  # Unique identifier
  name: "Home GPU Server"

local_api:
  url: "http://localhost:11434"  # Ollama default
  type: "openai"  # Ollama is OpenAI-compatible
  timeout: 120s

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

**For other services:**

vLLM:
```yaml
local_api:
  url: "http://localhost:8000"
  type: "openai"
  timeout: 120s
```

text-generation-inference:
```yaml
local_api:
  url: "http://localhost:8080"
  type: "openai"
  timeout: 120s
```

LocalAI:
```yaml
local_api:
  url: "http://localhost:8080"
  type: "openai"
  timeout: 120s
```

#### 4. Install and Start Service

```bash
# Copy systemd service
sudo cp deployments/systemd/securebridge-client.service /etc/systemd/system/

# Edit if needed (e.g., to require ollama.service)
sudo nano /etc/systemd/system/securebridge-client.service

# Reload systemd
sudo systemctl daemon-reload

# Enable and start
sudo systemctl enable securebridge-client
sudo systemctl start securebridge-client

# Check status
sudo systemctl status securebridge-client

# View logs
sudo journalctl -u securebridge-client -f
```

---

## Connecting Vector Databases

SecureBridge works with any OpenAI-compatible API. For vector databases with LLM frontends:

### Qdrant with Ollama

```bash
# Run Qdrant
docker run -p 6333:6333 qdrant/qdrant

# Configure your RAG application to use SecureBridge
curl -X POST https://bridge.yourdomain.com/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your-api-key" \
  -d '{
    "model": "mixtral:8x7b",
    "messages": [
      {"role": "system", "content": "Context from vector DB: ..."},
      {"role": "user", "content": "Question"}
    ]
  }'
```

### Weaviate + Custom Integration

If you have a custom service that wraps your vector DB + LLM:

1. Make sure it exposes an OpenAI-compatible endpoint
2. Point SecureBridge client to it:

```yaml
local_api:
  url: "http://localhost:8000"  # Your custom RAG service
  type: "openai"
  timeout: 120s
```

### LangChain/LlamaIndex Integration

```python
from langchain.chat_models import ChatOpenAI

# Point to your SecureBridge server
llm = ChatOpenAI(
    base_url="https://bridge.yourdomain.com/v1",
    api_key="your-api-key",
    model="mixtral:8x7b"
)

# Use with vector stores
from langchain.vectorstores import Qdrant
from langchain.chains import RetrievalQA

vectorstore = Qdrant(...)
qa_chain = RetrievalQA.from_chain_type(
    llm=llm,
    chain_type="stuff",
    retriever=vectorstore.as_retriever()
)

qa_chain.run("Your question")
```

---

## Testing the Connection

### 1. Check Server Health

```bash
curl https://bridge.yourdomain.com/health
```

Expected response:
```json
{
  "status": "healthy",
  "timestamp": "2024-12-02T10:30:00Z",
  "appliances": {
    "total": 1,
    "online": 1,
    "offline": 0
  }
}
```

### 2. Check Client Health (from client machine)

```bash
curl http://localhost:9091/health
```

### 3. Test Chat Completion

```bash
curl -X POST https://bridge.yourdomain.com/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your-api-key" \
  -d '{
    "model": "mixtral:8x7b",
    "messages": [
      {"role": "user", "content": "Hello! Can you hear me?"}
    ],
    "temperature": 0.7,
    "max_tokens": 100
  }'
```

---

## Troubleshooting

### Client Can't Connect to Server

```bash
# Check client logs
sudo journalctl -u securebridge-client -n 100

# Common issues:
# 1. Wrong server URL - verify it's correct
# 2. Wrong API key - must match server config
# 3. Firewall blocking - check ufw/iptables
# 4. TLS issues - verify certificate is valid

# Test connectivity
curl -v https://bridge.yourdomain.com/health
```

### Client Can't Reach Local API

```bash
# Check if Ollama is running
systemctl status ollama
curl http://localhost:11434/api/tags

# Check client config
sudo cat /etc/securebridge/client.yaml

# Test local API directly
curl http://localhost:11434/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "mixtral:8x7b",
    "messages": [{"role": "user", "content": "Test"}]
  }'
```

### View Detailed Logs

```bash
# Server logs
sudo journalctl -u securebridge-server -f --no-pager

# Client logs
sudo journalctl -u securebridge-client -f --no-pager

# Enable debug logging
sudo nano /etc/securebridge/server.yaml
# Set: logging.level: "debug"
sudo systemctl restart securebridge-server
```

---

## Security Checklist

- [ ] TLS enabled on server
- [ ] Strong random API keys generated
- [ ] Firewall configured
- [ ] Services running as non-root user
- [ ] Logs being rotated
- [ ] Monitoring/alerting set up
- [ ] Backup of configuration files
- [ ] Regular updates scheduled

---

## Monitoring

### Prometheus Integration

Add to your `prometheus.yml`:

```yaml
scrape_configs:
  - job_name: 'securebridge-server'
    static_configs:
      - targets: ['localhost:9090']

  - job_name: 'securebridge-client'
    static_configs:
      - targets: ['client-ip:9091']
```

### Log Rotation

```bash
sudo nano /etc/logrotate.d/securebridge
```

```
/var/log/securebridge/*.log {
    daily
    rotate 7
    compress
    delaycompress
    missingok
    notifempty
    create 0640 securebridge securebridge
}
```
