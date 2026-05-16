package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	// Create a temporary TOML file
	tomlContent := `[identity]
wallet_address = "0x1234567890abcdef1234567890abcdef12345678"
key_file = "keys/private.key"

[node]
name = "test-node"

[bootstrap]
nodes = ["node1.example.com:8080", "node2.example.com:8080"]

[acl]
allow = ["0x1111111111111111111111111111111111111111"]

[dns]
domain = "example.com"
`

	// Create temp file
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "config.toml")

	err := os.WriteFile(configPath, []byte(tomlContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create temp config file: %v", err)
	}

	// Load config
	config, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	// Verify all fields
	if config.Identity.WalletAddress != "0x1234567890abcdef1234567890abcdef12345678" {
		t.Errorf("Expected wallet_address '0x1234567890abcdef1234567890abcdef12345678', got %s", config.Identity.WalletAddress)
	}

	if config.Identity.KeyFile != "keys/private.key" {
		t.Errorf("Expected key_file 'keys/private.key', got %s", config.Identity.KeyFile)
	}

	if config.Node.Name != "test-node" {
		t.Errorf("Expected name 'test-node', got %s", config.Node.Name)
	}

	if len(config.Bootstrap.Nodes) != 2 {
		t.Errorf("Expected 2 bootstrap nodes, got %d", len(config.Bootstrap.Nodes))
	}

	if config.Bootstrap.Nodes[0] != "node1.example.com:8080" {
		t.Errorf("Expected first bootstrap node 'node1.example.com:8080', got %s", config.Bootstrap.Nodes[0])
	}

	if config.Bootstrap.Nodes[1] != "node2.example.com:8080" {
		t.Errorf("Expected second bootstrap node 'node2.example.com:8080', got %s", config.Bootstrap.Nodes[1])
	}

	if len(config.ACL.Allow) != 1 {
		t.Errorf("Expected 1 allowed address, got %d", len(config.ACL.Allow))
	}

	if config.ACL.Allow[0] != "0x1111111111111111111111111111111111111111" {
		t.Errorf("Expected allowed address '0x1111111111111111111111111111111111111111', got %s", config.ACL.Allow[0])
	}

	if config.DNS.Domain != "example.com" {
		t.Errorf("Expected domain 'example.com', got %s", config.DNS.Domain)
	}
}

func TestLoadConfigMissingFile(t *testing.T) {
	// Try to load a non-existent file
	_, err := Load("/nonexistent/path/config.toml")

	if err == nil {
		t.Error("Expected error for missing file, got nil")
	}
}

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	if config.DNS.Domain != "poly" {
		t.Errorf("Expected default DNS domain 'poly', got %s", config.DNS.Domain)
	}

	if config.Identity.WalletAddress != "" {
		t.Errorf("Expected empty default WalletAddress, got %s", config.Identity.WalletAddress)
	}
}