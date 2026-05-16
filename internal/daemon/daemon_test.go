package daemon

import (
	"context"
	"testing"
	"time"
)

func TestNewDaemon(t *testing.T) {
	cfg := &DaemonConfig{
		WalletAddress:  "0xABC1230000000000000000000000000000000000",
		NodeName:       "testnode",
		WGPrivateKey:   "test-key",
		WGPublicKey:    "test-pubkey",
		BootstrapNodes: []string{},
		AllowedWallets: []string{},
		DNSDomain:      "poly",
	}
	d, err := NewDaemon(cfg)
	if err != nil {
		t.Fatalf("NewDaemon: %v", err)
	}
	if d.VirtualIP() == "" {
		t.Error("VirtualIP should not be empty")
	}
}

func TestVirtualIPMatchesIPAM(t *testing.T) {
	cfg := &DaemonConfig{
		WalletAddress:  "0xABC1230000000000000000000000000000000000",
		NodeName:       "myserver",
		WGPrivateKey:   "key",
		WGPublicKey:    "pubkey",
		BootstrapNodes: []string{},
		AllowedWallets: []string{},
		DNSDomain:      "poly",
	}
	d, _ := NewDaemon(cfg)
	ip := d.VirtualIP()
	if ip == "" {
		t.Error("VirtualIP should not be empty")
	}
	d2, _ := NewDaemon(cfg)
	if d2.VirtualIP() != ip {
		t.Errorf("IPs should match: %s vs %s", ip, d2.VirtualIP())
	}
}

func TestDaemonContextCancel(t *testing.T) {
	cfg := &DaemonConfig{
		WalletAddress:  "0xABC1230000000000000000000000000000000000",
		NodeName:       "test",
		WGPrivateKey:   "key",
		WGPublicKey:    "pubkey",
		BootstrapNodes: []string{},
		AllowedWallets: []string{},
		DNSDomain:      "poly",
	}
	ctx, cancel := context.WithCancel(context.Background())
	d, _ := NewDaemon(cfg)

	done := make(chan error, 1)
	go func() {
		done <- d.Run(ctx)
	}()

	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Run returned error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Error("Run did not exit after context cancel")
	}
}
