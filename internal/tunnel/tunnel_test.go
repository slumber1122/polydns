package tunnel

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestGenerateKeyPair(t *testing.T) {
	privateKey, publicKey, err := GenerateKeyPair()
	if err != nil {
		// Skip if wg not installed
		if _, lookupErr := exec.LookPath("wg"); lookupErr != nil {
			t.Skip("wg command not found")
		}
		t.Fatalf("GenerateKeyPair: %v", err)
	}
	if privateKey == "" {
		t.Error("private key is empty")
	}
	if publicKey == "" {
		t.Error("public key is empty")
	}
	if privateKey == publicKey {
		t.Error("private and public keys should differ")
	}
}

func TestBuildWgQuickConfig(t *testing.T) {
	cfg := &InterfaceConfig{
		Name:       "polydns0",
		PrivateKey: "test-private-key",
		Address:    "100.64.12.34/32",
		ListenPort: 51820,
		Peers: []PeerConfig{
			{
				PublicKey:  "peer-public-key",
				AllowedIPs: "100.64.56.78/32",
				Endpoint:   "1.2.3.4:51820",
			},
		},
	}
	result := BuildWgQuickConfig(cfg)
	if result == "" {
		t.Error("config should not be empty")
	}
	if !strings.Contains(result, "[Interface]") {
		t.Error("missing [Interface] section")
	}
	if !strings.Contains(result, "[Peer]") {
		t.Error("missing [Peer] section")
	}
	if !strings.Contains(result, "100.64.12.34/32") {
		t.Error("missing address")
	}
	if !strings.Contains(result, "peer-public-key") {
		t.Error("missing peer public key")
	}
}

func TestSaveAndLoadPrivateKey(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/wg_private.key"
	key := "test-private-key-content"
	if err := SavePrivateKey(path, key); err != nil {
		t.Fatalf("SavePrivateKey: %v", err)
	}
	loaded, err := LoadPrivateKey(path)
	if err != nil {
		t.Fatalf("LoadPrivateKey: %v", err)
	}
	if loaded != key {
		t.Errorf("loaded = %q, want %q", loaded, key)
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0600 {
		t.Errorf("file permissions = %v, want 0600", info.Mode().Perm())
	}
}
