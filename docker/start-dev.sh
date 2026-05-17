#!/bin/bash
set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

echo "=== PolyDNS Docker Dev Setup ==="
echo "Project dir: $PROJECT_DIR"

cd "$PROJECT_DIR"

# Stop any existing containers
cd docker
sudo docker compose down 2>&1 | grep -v "level=warning" || true
cd "$PROJECT_DIR"

# Generate node configs
echo "Generating node configs..."
go run ./scripts/gen-node-config/ docker/node1-config node1 > /dev/null 2>&1
go run ./scripts/gen-node-config/ docker/node2-config node2 > /dev/null 2>&1

# Generate real WireGuard keys using Docker (since wg may not be on host)
echo "Generating WireGuard keys..."
WG_PRIV1=$(sudo docker run --rm polydns wg genkey)
WG_PUB1=$(echo "$WG_PRIV1" | sudo docker run --rm -i polydns wg pubkey)
WG_PRIV2=$(sudo docker run --rm polydns wg genkey)
WG_PUB2=$(echo "$WG_PRIV2" | sudo docker run --rm -i polydns wg pubkey)

echo "$WG_PRIV1" > docker/node1-config/wg_private.key
echo "$WG_PUB1" > docker/node1-config/wg_public.key
echo "$WG_PRIV2" > docker/node2-config/wg_private.key
echo "$WG_PUB2" > docker/node2-config/wg_public.key

# Read wallet addresses
WALLET1=$(grep wallet_address docker/node1-config/config.toml | cut -d'"' -f2)
WALLET2=$(grep wallet_address docker/node2-config/config.toml | cut -d'"' -f2)

echo "  Node1 wallet: $WALLET1"
echo "  Node2 wallet: $WALLET2"

# Start bootstrap node
echo ""
echo "Starting bootstrap node..."
cd docker
sudo docker compose up bootstrap -d 2>&1 | tail -5

sleep 3

# Get bootstrap peer ID
BOOTSTRAP_LINE=$(sudo docker compose logs bootstrap 2>&1 | grep "172.28" | head -1)
BOOTSTRAP_MULTIADDR=$(echo "$BOOTSTRAP_LINE" | sed 's/.*    //' | tr -d '\r')
echo "  Bootstrap: $BOOTSTRAP_MULTIADDR"

if [ -z "$BOOTSTRAP_MULTIADDR" ]; then
    echo "ERROR: Failed to get bootstrap multiaddr"
    sudo docker compose logs bootstrap
    exit 1
fi

cd "$PROJECT_DIR"

# Write node1 config
cat > docker/node1-config/config.toml << EOF2
[identity]
wallet_address = "$WALLET1"
key_file = "/root/.polydns/wg_private.key"

[node]
name = "node1"

[bootstrap]
nodes = [
  "$BOOTSTRAP_MULTIADDR",
]

[acl]
allow = [
  "$WALLET2",
]

[dns]
domain = "poly"
EOF2

# Write node2 config
cat > docker/node2-config/config.toml << EOF2
[identity]
wallet_address = "$WALLET2"
key_file = "/root/.polydns/wg_private.key"

[node]
name = "node2"

[bootstrap]
nodes = [
  "$BOOTSTRAP_MULTIADDR",
]

[acl]
allow = [
  "$WALLET1",
]

[dns]
domain = "poly"
EOF2

echo ""
echo "Starting node1 and node2..."
cd docker
sudo docker compose up node1 node2 -d 2>&1 | tail -5

sleep 5

echo ""
echo "=== All containers ==="
sudo docker compose ps 2>&1 | grep -v "level=warning"

echo ""
echo "=== Bootstrap logs ==="
sudo docker compose logs bootstrap 2>&1 | grep -v "level=warning" | tail -8

echo ""
echo "=== Node1 logs ==="
sudo docker compose logs node1 2>&1 | grep -v "level=warning" | tail -15

echo ""
echo "=== Node2 logs ==="
sudo docker compose logs node2 2>&1 | grep -v "level=warning" | tail -15
