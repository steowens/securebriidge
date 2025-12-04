# SecureBridge Quick Start Guide

##  5-Minute Setup

### Server Setup (Cloud VPS)

```bash
# 1. Upload binaries and configs to your server
scp -r securebridge/ user@your-server.com:~/

# 2. Install
cd securebridge
sudo ./scripts/install-server.sh

# 3. Edit config with generated keys
sudo nano /etc/securebridge/server.yaml

# 4. Start
sudo systemctl start securebridge-server
sudo systemctl enable securebridge-server

# 5. Check it's running
curl http://localhost:8080/health
```

### Client Setup (Your Local Machine with GPU)

```bash
# 1. Make sure Ollama is installed and running
ollama serve
ollama pull mixtral:8x7b

# 2. Install SecureBridge client
cd securebridge
sudo ./scripts/install-client.sh

# 3. Edit config with server details
sudo nano /etc/securebridge/client.yaml
# Update:
#   - server_url: wss://your-server.com/appliance/connect
#   - api_key: [appliance key from server setup]
#   - appliance_id: [generated during install]

# 4. Start
sudo systemctl start securebridge-client
sudo systemctl enable securebridge-client

# 5. Check connection
sudo journalctl -u securebridge-client -f
```

### Test It

```bash
curl -X POST http://your-server.com:8080/v1/chat/completions \
  -H "Authorization: Bearer YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "mixtral:8x7b",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'
```

---

## Configuration Checklist

### Server Config (`/etc/securebridge/server.yaml`)
- [ ] Set `server.port` (default: 8080)
- [ ] Enable TLS for production (`server.tls.enabled: true`)
- [ ] Add your API keys to `auth.api_keys`
- [ ] Add your appliance keys to `auth.appliance_keys`
- [ ] Configure fallback if desired (`fallback.enabled: true`)
- [ ] Set `ANTHROPIC_API_KEY` env var if using fallback

### Client Config (`/etc/securebridge/client.yaml`)
- [ ] Set `client.server_url` to your bridge server
- [ ] Set `client.api_key` (must match server's appliance key)
- [ ] Set unique `client.appliance_id`
- [ ] Set `client.name` (descriptive name)
- [ ] Set `local_api.url` (Ollama: http://localhost:11434)

---

## 🔌 Common Integrations

### Ollama (Default)
```yaml
local_api:
  url: "http://localhost:11434"
  type: "openai"
```

### vLLM
```yaml
local_api:
  url: "http://localhost:8000"
  type: "openai"
```

### text-generation-inference
```yaml
local_api:
  url: "http://localhost:8080"
  type: "openai"
```

### Custom RAG Service
```yaml
local_api:
  url: "http://localhost:5000"  # Your service
  type: "openai"
```

---

## 🐛 Troubleshooting

### Client can't connect

```bash
# Check client logs
sudo journalctl -u securebridge-client -n 50

# Common fixes:
# 1. Wrong URL - check server_url in client.yaml
# 2. Wrong key - verify api_key matches server
# 3. Firewall - ensure port 8080 is open
# 4. TLS issues - use ws:// for testing, wss:// for prod
```

### Local API not reachable

```bash
# Test Ollama directly
curl http://localhost:11434/api/tags

# If not working:
ollama serve  # Start Ollama
ollama list   # Check models
ollama pull mixtral:8x7b  # Pull a model
```

### View logs

```bash
# Server logs
sudo journalctl -u securebridge-server -f

# Client logs
sudo journalctl -u securebridge-client -f

# Enable debug mode
sudo nano /etc/securebridge/server.yaml
# Set: logging.level: "debug"
sudo systemctl restart securebridge-server
```

---

## Next Steps

- **Production Setup**: See `docs/DEPLOYMENT.md` for TLS, nginx, monitoring
- **Vector DB Integration**: See `docs/INTEGRATION.md` for RAG examples
- **API Reference**: Compatible with OpenAI API format
- **Multiple Models**: Just change the `model` parameter in requests

---

## Security Notes

1. **Always use TLS in production** - Set `server.tls.enabled: true`
2. **Generate strong keys** - Use `openssl rand -hex 32`
3. **Protect your config** - Contains sensitive keys
4. **Monitor logs** - Watch for failed auth attempts
5. **Keep updated** - Regularly update dependencies

---

## 💡 Example Usage

### Python
```python
from openai import OpenAI

client = OpenAI(
    base_url="https://bridge.yourdomain.com/v1",
    api_key="your-api-key"
)

response = client.chat.completions.create(
    model="mixtral:8x7b",
    messages=[{"role": "user", "content": "Hello!"}]
)

print(response.choices[0].message.content)
```

### JavaScript
```javascript
import OpenAI from 'openai';

const client = new OpenAI({
  baseURL: 'https://bridge.yourdomain.com/v1',
  apiKey: 'your-api-key'
});

const response = await client.chat.completions.create({
  model: 'mixtral:8x7b',
  messages: [{ role: 'user', content: 'Hello!' }]
});

console.log(response.choices[0].message.content);
```

### curl
```bash
curl -X POST https://bridge.yourdomain.com/v1/chat/completions \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "mixtral:8x7b",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'
```

---

## 📞 Support

- GitHub Issues: Report bugs and request features
- Documentation: `docs/` folder
- Technical Spec: `Document/TechnicalSpec.md`

---

## System Status Commands

```bash
# Check server health
curl http://localhost:8080/health

# Check client health
curl http://localhost:9091/health

# List connected appliances
curl -H "Authorization: Bearer your-api-key" \
  http://localhost:8080/admin/appliances

# View metrics
curl http://localhost:9090/metrics  # Server
curl http://localhost:9091/metrics  # Client
```
