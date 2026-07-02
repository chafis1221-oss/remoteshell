#!/bin/bash
set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo -e "${GREEN}RemoteShell Installer v0.01${NC}"

# Detect OS
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
if [ "$OS" != "linux" ]; then
    echo -e "${RED}Error: RemoteShell hanya mendukung Linux${NC}"
    exit 1
fi

# Detect ARCH
ARCH=$(uname -m)
case $ARCH in
    x86_64)
        ARCH="amd64"
        TTYD_ARCH="x86_64"
        ;;
    aarch64)
        ARCH="arm64"
        TTYD_ARCH="arm64"
        ;;
    armv7l)
        ARCH="armv7"
        TTYD_ARCH="armv7"
        ;;
    *)
        echo -e "${RED}Unsupported architecture: $ARCH${NC}"
        exit 1
        ;;
esac

echo -e "${YELLOW}Architecture: $ARCH${NC}"

# Check root
if [ "$EUID" -ne 0 ]; then
    echo -e "${RED}Please run as root (sudo)${NC}"
    exit 1
fi

# Create config dir
mkdir -p /etc/remoteshell

# Download remoteshell binary
echo -e "${GREEN}Downloading remoteshell...${NC}"
REMOTESHELL_URL="https://github.com/remoteshell/remoteshell/releases/latest/download/remoteshell-linux-${ARCH}"
curl -L -o /tmp/remoteshell "$REMOTESHELL_URL" || {
    echo -e "${RED}Failed to download remoteshell${NC}"
    exit 1
}
chmod +x /tmp/remoteshell
mv /tmp/remoteshell /usr/bin/remoteshell

# Download ttyd
echo -e "${GREEN}Downloading ttyd...${NC}"
TTYD_URL="https://github.com/tsl0922/ttyd/releases/latest/download/ttyd.${TTYD_ARCH}"
curl -L -o /tmp/ttyd "$TTYD_URL" || {
    echo -e "${RED}Failed to download ttyd${NC}"
    exit 1
}
chmod +x /tmp/ttyd
mv /tmp/ttyd /usr/local/bin/ttyd

# Create systemd service
echo -e "${GREEN}Installing systemd service...${NC}"
cat > /etc/systemd/system/remoteshell.service << 'EOF'
[Unit]
Description=RemoteShell Web Terminal
After=network.target

[Service]
User=root
ExecStart=/usr/bin/remoteshell start
Restart=always
RestartSec=10
PIDFile=/var/run/remoteshell.pid

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable remoteshell.service

echo -e "${GREEN}Instalasi selesai!${NC}"
echo ""
echo -e "${YELLOW}Langkah selanjutnya:${NC}"
echo "1. Jalankan: remoteshell setup"
echo "2. Setelah setup selesai: systemctl start remoteshell"
echo "3. Buka browser: http://$(hostname -I | awk '{print $1}'):8080"
echo ""
echo -e "${GREEN}Happy hacking!${NC}"