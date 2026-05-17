# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

PolyDNS is a decentralized mesh VPN using Polygon wallet signatures for identity (replacing centralized accounts like Tailscale). Nodes discover each other via libp2p DHT and connect through WireGuard tunnels.

## Commands

```bash
make build          # Build both binaries to bin/
make test           # Run all unit tests
make clean          # Remove bin/
go test ./internal/... -v -timeout 120s          # Run all tests verbose
go test ./internal/config/ -v                     # Run single package tests
go build ./cmd/polydns/                           # Build CLI only
go build ./cmd/polydns-bootstrap/                 # Build bootstrap only
```

## Architecture

```
CLI (cobra) → Daemon → { Discovery (libp2p DHT+PubSub), Tunnel (WireGuard), ACL, DNS (.poly), IPAM }
```

**Data flow:** `polydns register` generates WireGuard keys + wallet signature → stores in DHT → `polydns up` connects to bootstrap, discovers peers via DHT, establishes WireGuard tunnels → `ssh user@100.64.x.x`

**Virtual IPs:** Deterministic via `hash(wallet_address + node_name) → 100.64.x.x` (no DHCP needed).

## Key Modules

- `internal/identity/` — EIP-712 wallet signing/signature recovery using go-ethereum
- `internal/discovery/` — libp2p host with Kademlia DHT + GossipSub PubSub, custom `/polydns` protocol prefix
- `internal/tunnel/` — WireGuard key generation and wg-quick config via `os/exec` (calls `wg` command)
- `internal/acl/` — Local TOML allow-list with bidirectional verification
- `internal/ipam/` — Deterministic virtual IP allocation using keccak256
- `internal/dns/` — In-memory `.poly` domain resolver
- `internal/daemon/` — Orchestrator wiring all modules together
- `internal/config/` — TOML config file parsing

## Configuration

Config lives at `~/.polydns/config.toml`. Sensitive keys:
- `~/.polydns/wg_private.key` — WireGuard private key (0600 perms)
- `~/.polydns/wallet.key` — Ethereum wallet private key (0600 perms)

## Development Strategy

Current codebase is **Go MVP**. Plan is to validate the architecture, then rewrite in Rust using rust-libp2p.

## Testing

Tests use standard `go test`. The tunnel module's `TestGenerateKeyPair` requires `wireguard-tools` installed and skips gracefully if absent.

## Docker

One-command dev environment:

```bash
bash docker/start-dev.sh          # Build, configure, and launch bootstrap + 2 nodes
cd docker && sudo docker compose logs -f node1  # Watch logs
cd docker && sudo docker compose down            # Tear down
```

The script auto-generates WireGuard keys, wallet keys, configs with mutual ACL, and starts all three containers. Node configs are written to `docker/node{1,2}-config/` (gitignored).
