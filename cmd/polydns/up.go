package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/slumber1122/polydns/internal/config"
	"github.com/slumber1122/polydns/internal/daemon"
	"github.com/slumber1122/polydns/internal/identity"
	"github.com/slumber1122/polydns/internal/tunnel"
)

var upCmd = &cobra.Command{
	Use:   "up",
	Short: "Start the mesh VPN daemon",
	RunE:  runUp,
}

func init() {
	rootCmd.AddCommand(upCmd)
}

func runUp(cmd *cobra.Command, args []string) error {
	cfgPath, err := getConfigPath()
	if err != nil {
		return err
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// Load wallet key
	polydnsDir, _ := getPolydnsDir()
	hexKey, err := os.ReadFile(polydnsDir + "/wallet.key")
	if err != nil {
		return fmt.Errorf("load wallet key: %w", err)
	}

	walletKey, err := identity.LoadPrivateKey(string(hexKey))
	if err != nil {
		return fmt.Errorf("invalid wallet key: %w", err)
	}
	walletAddr := identity.GetAddress(walletKey)
	fmt.Printf("Wallet: %s\n", walletAddr)

	// Load WireGuard key
	wgKey, err := tunnel.LoadPrivateKey(cfg.Identity.KeyFile)
	if err != nil {
		return fmt.Errorf("load WireGuard key: %w", err)
	}

	wgPubKey, err := tunnel.DerivePublicKey(wgKey)
	if err != nil {
		return fmt.Errorf("derive WG public key: %w", err)
	}

	daemonCfg := &daemon.DaemonConfig{
		WalletAddress:  cfg.Identity.WalletAddress,
		NodeName:       cfg.Node.Name,
		WGPrivateKey:   wgKey,
		WGPublicKey:    wgPubKey,
		BootstrapNodes: cfg.Bootstrap.Nodes,
		AllowedWallets: cfg.ACL.Allow,
		DNSDomain:      cfg.DNS.Domain,
	}

	d, err := daemon.NewDaemon(daemonCfg)
	if err != nil {
		return fmt.Errorf("create daemon: %w", err)
	}

	fmt.Printf("Virtual IP: %s\n", d.VirtualIP())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		fmt.Println("\nShutting down...")
		cancel()
	}()

	fmt.Println("Starting mesh daemon...")
	return d.Run(ctx)
}
