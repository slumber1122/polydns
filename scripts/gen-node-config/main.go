package main

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/slumber1122/polydns/internal/identity"
	"github.com/slumber1122/polydns/internal/ipam"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: gen-node-config <output-dir> <node-name>\n")
		os.Exit(1)
	}

	outputDir := os.Args[1]
	nodeName := os.Args[2]

	privateKey, err := crypto.GenerateKey()
	if err != nil {
		fmt.Fprintf(os.Stderr, "generate key: %v\n", err)
		os.Exit(1)
	}

	hexKey := hex.EncodeToString(crypto.FromECDSA(privateKey))
	walletAddr := crypto.PubkeyToAddress(privateKey.PublicKey).Hex()
	virtualIP := ipam.Allocate(walletAddr, nodeName)

	message := identity.BuildRegisterMessage(nodeName, 1706000000)
	signature, _ := identity.SignMessage(message, privateKey)

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir: %v\n", err)
		os.Exit(1)
	}

	os.WriteFile(filepath.Join(outputDir, "wallet.key"), []byte(hexKey), 0600)
	os.WriteFile(filepath.Join(outputDir, "wg_private.key"), []byte("dummy-wg-key-for-testing"), 0600)

	wgKeyPath := filepath.Join(outputDir, "wg_private.key")

	config := fmt.Sprintf(`[identity]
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

	os.WriteFile(filepath.Join(outputDir, "config.toml"), []byte(config), 0644)

	fmt.Printf("NODE_NAME=%s\n", nodeName)
	fmt.Printf("WALLET=%s\n", walletAddr)
	fmt.Printf("VIRTUAL_IP=%s\n", virtualIP)
	fmt.Printf("SIGNATURE=%s\n", signature)
	fmt.Printf("HEX_KEY=%s\n", hexKey)
}
