#!/bin/bash
set -e

echo "=== PolyDNS Integration Test ==="

# Build binaries
echo "Building..."
go build -o /tmp/polydns ./cmd/polydns
go build -o /tmp/polydns-bootstrap ./cmd/polydns-bootstrap

# Start bootstrap node in background
echo "Starting bootstrap node..."
/tmp/polydns-bootstrap 9401 &
BOOTSTRAP_PID=$!
sleep 2

# Create temp directories
NODE1_DIR=$(mktemp -d)
NODE2_DIR=$(mktemp -d)

cleanup() {
    kill $BOOTSTRAP_PID 2>/dev/null || true
    rm -rf "$NODE1_DIR" "$NODE2_DIR"
}
trap cleanup EXIT

echo "Bootstrap PID: $BOOTSTRAP_PID"

# Generate test wallet keys
# (In a real test, we'd generate fresh keys)
echo ""
echo "Integration test setup complete."
echo "Bootstrap running on port 9401 (PID $BOOTSTRAP_PID)"
echo ""
echo "Manual test steps:"
echo "1. Run: /tmp/polydns register --name node1"
echo "2. Run: /tmp/polydns register --name node2"
echo "3. Add each other's wallet to ACL"
echo "4. Run: /tmp/polydns up (on both)"
echo "5. Try: ssh user@<virtual-ip>"

# Wait for bootstrap
wait $BOOTSTRAP_PID