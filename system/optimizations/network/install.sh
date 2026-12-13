#!/bin/bash
# Network Optimization Installer
set -euo pipefail
umask 077

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "[*] Installing network optimization..."

INTERFACE="${1:-${NETWORK_INTERFACE:-}}"
if [[ -z "$INTERFACE" ]]; then
    INTERFACE="$(ip -o -4 route show to default 2>/dev/null | awk '{print $5}' | head -n1)"
fi
if [[ ! "$INTERFACE" =~ ^[A-Za-z0-9_.-]+$ || "$INTERFACE" == "." || "$INTERFACE" == ".." || ! -d "/sys/class/net/$INTERFACE" ]]; then
    echo "Invalid or unknown network interface: $INTERFACE" >&2
    echo "Pass one explicitly: NETWORK_INTERFACE=enp3s0 $0" >&2
    exit 2
fi

RENDERED_RULES="$(mktemp)"
trap 'rm -f "$RENDERED_RULES"' EXIT
sed "s/{{INTERFACE}}/$INTERFACE/g" "$SCRIPT_DIR/99-network-rps.rules.template" > "$RENDERED_RULES"

# Backup existing configs
sudo cp /etc/sysctl.d/99-network-performance.conf \
    /etc/sysctl.d/99-network-performance.conf.backup 2>/dev/null || true
sudo cp /etc/udev/rules.d/99-network-rps.rules \
    /etc/udev/rules.d/99-network-rps.rules.backup 2>/dev/null || true

# Install sysctl config
sudo cp "$SCRIPT_DIR/99-network-performance.conf" /etc/sysctl.d/

# Install udev rules
sudo cp "$RENDERED_RULES" /etc/udev/rules.d/99-network-rps.rules

# Apply immediately
sudo sysctl --system > /dev/null 2>&1
sudo udevadm control --reload-rules

echo "[✓] Network optimization installed"
echo "    Congestion control: $(sysctl -n net.ipv4.tcp_congestion_control)"
echo "    Max buffer: $(sysctl -n net.core.rmem_max)"
echo "    RPS interface: $INTERFACE"
