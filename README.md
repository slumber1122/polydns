# PolyDNS

Decentralized mesh VPN using Polygon wallet signatures for identity. No central auth server — your wallet is your account.

## How It Works

```
CLI (cobra) -> Daemon -> { Discovery (libp2p DHT+PubSub), Tunnel (WireGuard), ACL, DNS (.poly), IPAM }
```

1. `polydns register` — generate WireGuard keys, sign with wallet, store in DHT
2. `polydns up` — connect to bootstrap, discover peers via DHT, establish WireGuard tunnels
3. `ssh user@100.64.x.x` — connect to any node on the mesh

Virtual IPs are deterministic: `hash(wallet_address + node_name) -> 100.64.x.x` (no DHCP needed).

## Quick Start

### Build

```bash
make build    # Build polydns and polydns-bootstrap to bin/
make test     # Run all unit tests
```

Requires Go 1.25+ and `wireguard-tools` installed.

### Docker Dev Environment

```bash
bash docker/start-dev.sh
```

This launches a 3-node test mesh (bootstrap + node1 + node2) with auto-generated keys and mutual ACL.

### CLI Commands

```bash
polydns register              # Generate keys, sign with wallet, create config
polydns up                    # Start daemon, connect to mesh
polydns down                  # Stop daemon
polydns status                # Show mesh status
polydns allow <wallet_addr>   # Add wallet to ACL allow list
```

## Architecture

| Module | Path | Description |
|--------|------|-------------|
| Identity | `internal/identity/` | EIP-712 wallet signing/signature recovery |
| Discovery | `internal/discovery/` | libp2p Kademlia DHT + GossipSub PubSub |
| Tunnel | `internal/tunnel/` | WireGuard key mgmt and wg-quick config |
| ACL | `internal/acl/` | Local TOML allow-list, bidirectional check |
| IPAM | `internal/ipam/` | Deterministic virtual IP via keccak256 |
| DNS | `internal/dns/` | In-memory `.poly` domain resolver |
| Daemon | `internal/daemon/` | Orchestrator wiring all modules |
| Config | `internal/config/` | TOML config file parsing |

## Configuration

Config lives at `~/.polydns/config.toml`:

```toml
[identity]
wallet_address = "0x..."
key_file = "/root/.polydns/wg_private.key"

[node]
name = "my-server"

[bootstrap]
nodes = ["/ip4/1.2.3.4/tcp/9400/p2p/12D3KooW..."]

[acl]
allow = ["0x..."]

[dns]
domain = "poly"
```

Sensitive files (0600 perms):
- `~/.polydns/wg_private.key` — WireGuard private key
- `~/.polydns/wallet.key` — Ethereum wallet private key

## Development Roadmap

- [x] Go MVP — validate architecture
- [ ] Rust rewrite using rust-libp2p
- [ ] NAT traversal / relay
- [ ] Mobile client
- [ ] Smart contract integration

## License

MIT
