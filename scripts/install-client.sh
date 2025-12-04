#!/bin/bash
set -e

# SecureBridge Client Installation Script
# Run with: sudo ./scripts/install-client.sh

echo "=== SecureBridge Client Installation ==="
echo

# Check if running as root
if [ "$EUID" -ne 0 ]; then
    echo "Please run as root (use sudo)"
    exit 1
fi

# Variables
BINARY_PATH="/usr/local/bin/securebridge-client"
CONFIG_DIR="/etc/securebridge"
LOG_DIR="/var/log/securebridge"
WORK_DIR="/opt/securebridge"
SERVICE_FILE="/etc/systemd/system/securebridge-client.service"

# Create user
echo "Creating service user..."
if ! id securebridge &>/dev/null; then
    useradd -r -s /bin/false securebridge
    echo "✓ User 'securebridge' created"
else
    echo "✓ User 'securebridge' already exists"
fi

# Create directories
echo "Creating directories..."
mkdir -p "$CONFIG_DIR"
mkdir -p "$LOG_DIR"
mkdir -p "$WORK_DIR"

chown securebridge:securebridge "$LOG_DIR"
chown securebridge:securebridge "$WORK_DIR"

echo "✓ Directories created"

# Install binary
echo "Installing binary..."
if [ -f "bin/securebridge-client" ]; then
    cp bin/securebridge-client "$BINARY_PATH"
    chmod +x "$BINARY_PATH"
    echo "✓ Binary installed to $BINARY_PATH"
elif [ -f "securebridge-client" ]; then
    cp securebridge-client "$BINARY_PATH"
    chmod +x "$BINARY_PATH"
    echo "✓ Binary installed to $BINARY_PATH"
else
    echo "✗ Error: Binary not found. Please build first with 'make build-client'"
    exit 1
fi

# Install configuration
echo "Installing configuration..."
if [ ! -f "$CONFIG_DIR/client.yaml" ]; then
    if [ -f "config/client.yaml" ]; then
        cp config/client.yaml "$CONFIG_DIR/client.yaml"
        echo "✓ Configuration installed to $CONFIG_DIR/client.yaml"
    else
        echo "✗ Warning: config/client.yaml not found, you'll need to create it manually"
    fi
else
    echo "✓ Configuration already exists at $CONFIG_DIR/client.yaml"
fi

# Generate unique appliance ID
APPLIANCE_ID="appliance-$(openssl rand -hex 8)"
echo "Generated Appliance ID: $APPLIANCE_ID"

# Install systemd service
echo "Installing systemd service..."
if [ -f "deployments/systemd/securebridge-client.service" ]; then
    cp deployments/systemd/securebridge-client.service "$SERVICE_FILE"
    systemctl daemon-reload
    echo "✓ Systemd service installed"
else
    echo "✗ Warning: systemd service file not found"
fi

# Check for Ollama
echo
echo "Checking for Ollama..."
if systemctl is-active --quiet ollama 2>/dev/null; then
    echo "✓ Ollama service is running"
elif command -v ollama &> /dev/null; then
    echo "⚠ Ollama is installed but not running as a service"
    echo "  Start with: ollama serve"
else
    echo "⚠ Ollama not found"
    echo "  Install from: https://ollama.com/download"
fi

# Summary
echo
echo "=== Installation Complete ==="
echo
echo "Next steps:"
echo "1. Edit configuration: sudo nano $CONFIG_DIR/client.yaml"
echo "   - Set server_url to your bridge server"
echo "   - Set api_key to the appliance key from server"
echo "   - Set appliance_id to: $APPLIANCE_ID"
echo "   - Set local_api.url to your Ollama/API endpoint"
echo "2. Make sure Ollama is running: ollama serve"
echo "3. Pull a model: ollama pull mixtral:8x7b"
echo "4. Start service: sudo systemctl start securebridge-client"
echo "5. Enable on boot: sudo systemctl enable securebridge-client"
echo "6. Check status: sudo systemctl status securebridge-client"
echo "7. View logs: sudo journalctl -u securebridge-client -f"
echo
