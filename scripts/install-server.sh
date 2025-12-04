#!/bin/bash
set -e

# SecureBridge Server Installation Script
# Run with: sudo ./scripts/install-server.sh

echo "=== SecureBridge Server Installation ==="
echo

# Check if running as root
if [ "$EUID" -ne 0 ]; then
    echo "Please run as root (use sudo)"
    exit 1
fi

# Variables
BINARY_PATH="/usr/local/bin/securebridge-server"
CONFIG_DIR="/etc/securebridge"
LOG_DIR="/var/log/securebridge"
WORK_DIR="/opt/securebridge"
SERVICE_FILE="/etc/systemd/system/securebridge-server.service"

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
if [ -f "bin/securebridge-server" ]; then
    cp bin/securebridge-server "$BINARY_PATH"
    chmod +x "$BINARY_PATH"
    echo "✓ Binary installed to $BINARY_PATH"
elif [ -f "securebridge-server" ]; then
    cp securebridge-server "$BINARY_PATH"
    chmod +x "$BINARY_PATH"
    echo "✓ Binary installed to $BINARY_PATH"
else
    echo "✗ Error: Binary not found. Please build first with 'make build-server'"
    exit 1
fi

# Install configuration
echo "Installing configuration..."
if [ ! -f "$CONFIG_DIR/server.yaml" ]; then
    if [ -f "config/server.yaml" ]; then
        cp config/server.yaml "$CONFIG_DIR/server.yaml"
        echo "✓ Configuration installed to $CONFIG_DIR/server.yaml"
    else
        echo "✗ Warning: config/server.yaml not found, you'll need to create it manually"
    fi
else
    echo "✓ Configuration already exists at $CONFIG_DIR/server.yaml"
fi

# Generate API keys
echo
echo "Generating secure API keys..."
API_KEY=$(openssl rand -hex 32)
APPLIANCE_KEY=$(openssl rand -hex 32)

echo "Generated keys (SAVE THESE!):"
echo "  API Key:       $API_KEY"
echo "  Appliance Key: $APPLIANCE_KEY"
echo

# Install systemd service
echo "Installing systemd service..."
if [ -f "deployments/systemd/securebridge-server.service" ]; then
    cp deployments/systemd/securebridge-server.service "$SERVICE_FILE"
    systemctl daemon-reload
    echo "✓ Systemd service installed"
else
    echo "✗ Warning: systemd service file not found"
fi

# Summary
echo
echo "=== Installation Complete ==="
echo
echo "Next steps:"
echo "1. Edit configuration: sudo nano $CONFIG_DIR/server.yaml"
echo "2. Update API keys with the generated keys above"
echo "3. (Optional) Set ANTHROPIC_API_KEY: export ANTHROPIC_API_KEY=your-key"
echo "4. Start service: sudo systemctl start securebridge-server"
echo "5. Enable on boot: sudo systemctl enable securebridge-server"
echo "6. Check status: sudo systemctl status securebridge-server"
echo "7. View logs: sudo journalctl -u securebridge-server -f"
echo
