# PolyDNS — 去中心化 Mesh VPN 设计文档

## 概述

PolyDNS 是一个基于钱包身份的去中心化 Mesh VPN，用 Polygon 钱包签名替代中心化账号体系。用户通过 `polydns up` 建立 WireGuard mesh 网络，直接用 `ssh user@100.64.x.x` 访问远程设备。

**核心场景：** 用户在 Linux 机器上安装 polydns，用钱包签名注册身份，通过 mesh 网络直接 SSH 到自己的其他设备。

## 技术决策

| 决策 | 选择 | 理由 |
|------|------|------|
| MVP 语言 | Go | 复用 go-libp2p 生态，快速验证 |
| 长期语言 | Rust | 后期重写，追求性能和工程质量 |
| 节点发现 | libp2p DHT (Kademlia) | 成熟的去中心化发现机制，无需 IPFS |
| 隧道 | WireGuard 内核模块 | 高性能，通过 `wg` 命令配置 |
| 身份 | Polygon 钱包签名 (EIP-712) | 去中心化身份，无中心化账号 |
| ACL | 本地 TOML 配置 | MVP 够用，后续可演进到链上 |
| Bootstrap | 自建节点，本地 Docker 开发 | 开发阶段 docker-compose，生产用 VPS |

## 架构

```
┌────────────────────────────────────────────────────┐
│                   polydns CLI                       │
│  register | up | down | status | allow | list       │
└───────────────────────┬────────────────────────────┘
                        │
┌───────────────────────▼────────────────────────────┐
│               PolyDNS Daemon                        │
│                                                     │
│  ┌──────────────┐  ┌──────────────┐  ┌───────────┐ │
│  │  Identity     │  │  Discovery   │  │  Tunnel   │ │
│  │  钱包签名     │  │  libp2p DHT  │  │  WireGuard│ │
│  │  EIP-712     │  │  Kademlia    │  │  内核模块  │ │
│  └──────────────┘  └──────────────┘  └───────────┘ │
│  ┌──────────────┐  ┌──────────────┐  ┌───────────┐ │
│  │  ACL         │  │  Relay       │  │  Mesh DNS │ │
│  │  本地 toml   │  │  NAT穿透中继 │  │  .poly    │ │
│  └──────────────┘  └──────────────┘  └───────────┘ │
└───────────────────────┬────────────────────────────┘
           │            │            │
    ┌──────▼──┐   ┌─────▼────┐  ┌───▼────────┐
    │ Polygon │   │ libp2p   │  │ WireGuard  │
    │ 钱包签名 │   │ P2P 网络  │  │ 内核隧道   │
    └─────────┘   └──────────┘  └────────────┘
```

## 协议流程

### Phase 1: 注册（每台设备一次）

```
$ polydns register --name myserver

1. 生成 WireGuard 密钥对
   私钥 → ~/.polydns/wg_private.key (仅本地)
   公钥 → 将分享给其他节点

2. 钱包签名
   消息: "polydns-register-myserver-{timestamp}"
   签名证明钱包 0xABC... 拥有此节点

3. 发布到 libp2p DHT
   Key:   /polydns/node/{wallet_address}/{node_name}
   Value: { wg_pubkey, wallet, name, signature, registered_at }

4. 写入本地配置 ~/.polydns/config.toml
```

### Phase 2: 节点发现（polydns up）

```
$ polydns up

1. 用钱包签名证明身份
2. 计算虚拟 IP: hash(wallet + node_name) → 100.64.x.x
3. 连接 bootstrap 节点，加入 DHT 网络
4. 广播在线状态:
   Key:   /polydns/online/{wallet}/{node}
   Value: { endpoint, virtual_ip, nat_type, last_seen }
5. 遍历 ACL allow 列表，DHT 查询允许连接的节点
6. 双向 ACL 验证
```

### Phase 3: 建立隧道

```
1. 直连尝试 — 用对方的 endpoint 尝试 UDP 直连
2. NAT 穿透 — STUN 探测 NAT 类型，UDP 打洞
3. Relay 中继 — 对称 NAT fallback，通过 libp2p relay 转发
4. WireGuard 隧路建立 → 路由 100.64.x.x/32 → wg0
```

## DHT 数据结构

### 节点注册（静态，注册时写入）

```
/polydns/node/{wallet}/{name}
{
  "wg_pubkey": "aB3xK9...",
  "wallet": "0xABC...",
  "name": "myserver",
  "signature": "0xsig...",
  "registered_at": 1706000000
}
```

### 在线状态（动态，通过 PubSub 实时广播）

```
/polydns/online/{wallet}/{name}
{
  "endpoint": "203.x.x.x:51820",
  "virtual_ip": "100.64.12.34",
  "nat_type": "cone",
  "last_seen": 1706000060,
  "relay_available": true
}
```

## ACL 验证

双向验证：Alice 连 Bob 时，Alice 的 allow 列表必须包含 Bob 的钱包，同时 Bob 的 allow 列表也必须包含 Alice 的钱包。任一方拒绝即不建立隧道。

## 虚拟 IP 分配

确定性生成，不需要 DHCP：

```
virtual_ip = 100.64.{hash(wallet + node_name) 取前2字节}
```

所有节点独立计算，结果一致。

## CLI 接口

```
polydns register --name <name>        # 注册节点
polydns up                            # 启动 mesh
polydns down                          # 停止 mesh
polydns status                        # 查看状态
polydns allow <wallet_address>        # 授权钱包访问
polydns list                          # 列出已知节点
```

## 配置文件 `~/.polydns/config.toml`

```toml
[identity]
wallet_address = "0xABC123..."
key_file = "~/.polydns/wg_private.key"

[node]
name = "myserver"

[bootstrap]
nodes = [
  "/ip4/1.2.3.4/tcp/9400/p2p/QmBootstrap...",
  "/dns4/bootstrap.polydns.io/tcp/9400/p2p/QmBootstrap2...",
]

[acl]
allow = [
  "0xDEF456...",
]

[dns]
domain = "poly"
```

钱包签名通过私钥文件提供，daemon 启动时自动读取签名。

## 项目模块结构

```
polydns/
├── cmd/
│   ├── polydns/           # CLI 入口
│   └── polydns-bootstrap/ # Bootstrap 节点服务
├── internal/
│   ├── identity/          # 钱包签名验证 (EIP-712)
│   ├── discovery/         # libp2p DHT 节点发现 + PubSub
│   ├── tunnel/            # WireGuard 隧道管理 (调 wg 命令)
│   ├── acl/               # 本地 ACL 配置读取 + 双向验证
│   ├── ipam/              # 虚拟 IP 确定性分配
│   ├── dns/               # Mesh DNS 解析 (.poly 域)
│   ├── relay/             # NAT 穿透 + relay 逻辑
│   └── config/            # 配置文件解析
├── docker/
│   ├── Dockerfile
│   └── docker-compose.yml # 本地开发环境 (bootstrap + 2 个测试节点)
├── contracts/             # 预留，MVP 不使用
└── go.mod
```

### 模块依赖关系

```
cmd/polydns
  ├── identity (钱包签名)
  ├── discovery (libp2p) ──→ identity (验证对端签名)
  ├── tunnel (WireGuard) ──→ ipam (分配虚拟 IP)
  ├── acl (本地配置) ────→ identity (钱包地址匹配)
  ├── dns (.poly 解析) ──→ discovery (查询节点 IP)
  └── relay (NAT 穿透) ──→ discovery (找 relay 节点)
```

## 开发策略

1. **Go MVP** — 用 Go + go-libp2p 快速实现核心功能
2. **Docker Compose 本地验证** — bootstrap + 多个 polydns 实例
3. **VPS 公网部署** — 验证 NAT 穿透和真实网络环境
4. **Rust 重写** — 验证可行后用 rust-libp2p 重写

## MVP 不做的事

- 不嵌 IPFS（用 libp2p DHT 替代）
- 不写 Solidity 合约（仅钱包签名）
- 不做手机客户端
- 不做 Windows/macOS（仅 Linux）
- 不做链上 ACL（本地配置）
- 不做经济激励/代币

## 演进路线（MVP 之后）

- Polygon 智能合约 Registry（链上身份注册 + ACL）
- IPFS 存储静态节点元数据（可选）
- 多平台支持（macOS, Windows, Android, iOS）
- 社区 volunteer relay 节点网络
- Web 管理面板
