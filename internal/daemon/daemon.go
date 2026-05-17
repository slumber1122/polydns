package daemon

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/slumber1122/polydns/internal/acl"
	"github.com/slumber1122/polydns/internal/discovery"
	"github.com/slumber1122/polydns/internal/dns"
	"github.com/slumber1122/polydns/internal/ipam"
)

type DaemonConfig struct {
	WalletAddress  string
	NodeName       string
	WGPrivateKey   string
	WGPublicKey    string
	Signature      string
	BootstrapNodes []string
	AllowedWallets []string
	DNSDomain      string
}

type Daemon struct {
	cfg       *DaemonConfig
	virtualIP string
	acl       *acl.ACL
	dns       *dns.Resolver
	disc      *discovery.Discovery
	mu        sync.RWMutex
	peers     map[string]*discovery.OnlineStatus
}

func NewDaemon(cfg *DaemonConfig) (*Daemon, error) {
	virtualIP := ipam.Allocate(cfg.WalletAddress, cfg.NodeName)
	accessControl := acl.New(cfg.AllowedWallets)
	resolver := dns.NewResolver(cfg.DNSDomain)

	return &Daemon{
		cfg:       cfg,
		virtualIP: virtualIP,
		acl:       accessControl,
		dns:       resolver,
		peers:     make(map[string]*discovery.OnlineStatus),
	}, nil
}

func (d *Daemon) Run(ctx context.Context) error {
	disc, err := discovery.NewDiscovery(ctx, 9400)
	if err != nil {
		if ctx.Err() != nil {
			return nil // context cancelled during init, graceful shutdown
		}
		return fmt.Errorf("init discovery: %w", err)
	}
	d.disc = disc
	defer disc.Close()

	log.Printf("daemon started: %s (%s), peer ID: %s",
		d.cfg.NodeName, d.virtualIP, disc.PeerID())

	if len(d.cfg.BootstrapNodes) > 0 {
		if err := disc.ConnectToBootstrap(ctx, d.cfg.BootstrapNodes); err != nil {
			log.Printf("warning: bootstrap connection: %v", err)
		}
	}

	record := &discovery.NodeRecord{
		WGPublicKey:  d.cfg.WGPublicKey,
		Wallet:       d.cfg.WalletAddress,
		Name:         d.cfg.NodeName,
		Signature:    d.cfg.Signature,
		RegisteredAt: 0,
	}
	if err := disc.PutNodeRecord(ctx, record); err != nil {
		log.Printf("warning: DHT register: %v", err)
	}

	status := &discovery.OnlineStatus{
		Wallet:     d.cfg.WalletAddress,
		Name:       d.cfg.NodeName,
		VirtualIP:  d.virtualIP,
		NATType:    "unknown",
		RelayAvail: false,
	}
	if err := disc.BroadcastOnlineStatus(ctx, status); err != nil {
		log.Printf("warning: broadcast status: %v", err)
	}

	statusCh := disc.ListenOnlineStatus(ctx)

	// Periodically re-broadcast so new peers can discover us
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if err := disc.BroadcastOnlineStatus(ctx, status); err != nil {
					log.Printf("warning: re-broadcast: %v", err)
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			log.Println("daemon shutting down")
			return nil
		case peerStatus := <-statusCh:
			if peerStatus == nil {
				continue
			}
			d.handlePeerStatus(peerStatus)
		}
	}
}

func (d *Daemon) handlePeerStatus(status *discovery.OnlineStatus) {
	key := status.Wallet + "/" + status.Name
	d.mu.Lock()
	d.peers[key] = status
	d.mu.Unlock()

	d.dns.AddRecord(status.Name, status.VirtualIP)

	if d.acl.IsAllowed(status.Wallet) {
		log.Printf("peer discovered: %s (%s) at %s — allowed",
			status.Name, status.VirtualIP, status.Endpoint)
	} else {
		log.Printf("peer discovered: %s (%s) — not in ACL, skipping tunnel",
			status.Name, status.VirtualIP)
	}
}

func (d *Daemon) VirtualIP() string {
	return d.virtualIP
}

func (d *Daemon) Peers() map[string]*discovery.OnlineStatus {
	d.mu.RLock()
	defer d.mu.RUnlock()
	result := make(map[string]*discovery.OnlineStatus, len(d.peers))
	for k, v := range d.peers {
		result[k] = v
	}
	return result
}

func (d *Daemon) DNSResolver() *dns.Resolver {
	return d.dns
}
