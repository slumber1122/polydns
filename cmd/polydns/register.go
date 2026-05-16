package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/slumber1122/polydns/internal/identity"
	"github.com/slumber1122/polydns/internal/tunnel"
)

var nodeName string

func init() {
	registerCmd.Flags().StringVar(&nodeName, "name", "", "node name (required)")
	registerCmd.MarkFlagRequired("name")
	rootCmd.AddCommand(registerCmd)
}

var registerCmd = &cobra.Command{
	Use:   "register --name <node-name>",
	Short: "Register this node with wallet identity",
	RunE:  runRegister,
}

func runRegister(cmd *cobra.Command, args []string) error {
	polydnsDir, err := getPolydnsDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(polydnsDir, 0700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}

	// Generate WireGuard keys
	fmt.Println("Generating WireGuard key pair...")
	privateKey, publicKey, err := tunnel.GenerateKeyPair()
	if err != nil {
		return fmt.Errorf("generate WireGuard keys: %w", err)
	}

	wgKeyPath := filepath.Join(polydnsDir, "wg_private.key")
	if err := tunnel.SavePrivateKey(wgKeyPath, privateKey); err != nil {
		return fmt.Errorf("save WireGuard key: %w", err)
	}
	fmt.Printf("  WireGuard private key saved to %s\n", wgKeyPath)

	// Wallet signing
	fmt.Println("\nPaste your wallet private key (hex, without 0x prefix):")
	var hexKey string
	fmt.Scanln(&hexKey)

	walletKey, err := identity.LoadPrivateKey(hexKey)
	if err != nil {
		return fmt.Errorf("invalid private key: %w", err)
	}
	walletAddr := identity.GetAddress(walletKey)
	fmt.Printf("  Wallet: %s\n", walletAddr)

	timestamp := time.Now().Unix()
	message := identity.BuildRegisterMessage(nodeName, timestamp)
	signature, err := identity.SignMessage(message, walletKey)
	if err != nil {
		return fmt.Errorf("sign message: %w", err)
	}
	fmt.Printf("  Signed: %s\n", message)
	_ = signature

	// Save wallet key for daemon
	walletKeyPath := filepath.Join(polydnsDir, "wallet.key")
	os.WriteFile(walletKeyPath, []byte(hexKey), 0600)

	// Write config
	cfgPath := filepath.Join(polydnsDir, "config.toml")
	cfgContent := fmt.Sprintf(`[identity]
wallet_address = "%s"
key_file = "%s"

[node]
name = "%s"

[bootstrap]
nodes = []

[acl]
allow = []

[dns]
domain = "poly"
`, walletAddr, wgKeyPath, nodeName)

	if err := os.WriteFile(cfgPath, []byte(cfgContent), 0644); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	fmt.Printf("\n  Config saved to %s\n", cfgPath)

	fmt.Printf("\nRegistration complete! Node: %s, Wallet: %s\n", nodeName, walletAddr)
	fmt.Printf("Public key: %s\n", publicKey)
	fmt.Println("\nNext: edit config to add bootstrap nodes and allowed wallets, then run `polydns up`")

	return nil
}
