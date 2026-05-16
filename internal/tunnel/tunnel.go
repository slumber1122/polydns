package tunnel

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// InterfaceConfig holds the WireGuard interface configuration.
type InterfaceConfig struct {
	Name       string
	PrivateKey string
	Address    string
	ListenPort int
	Peers      []PeerConfig
}

// PeerConfig holds the WireGuard peer configuration.
type PeerConfig struct {
	PublicKey  string
	AllowedIPs string
	Endpoint   string
}

// GenerateKeyPair generates a WireGuard private/public key pair
// by running "wg genkey", waiting for it to finish, then piping
// the result to "wg pubkey".
func GenerateKeyPair() (privateKey, publicKey string, err error) {
	// Step 1: generate private key
	genkeyCmd := exec.Command("wg", "genkey")
	privOut, err := genkeyCmd.Output()
	if err != nil {
		return "", "", fmt.Errorf("wg genkey: %w", err)
	}
	privateKey = strings.TrimSpace(string(privOut))

	// Step 2: derive public key from private key
	publicKey, err = DerivePublicKey(privateKey)
	if err != nil {
		return "", "", err
	}

	return privateKey, publicKey, nil
}

// DerivePublicKey derives the public key from a WireGuard private key
// by piping it to "wg pubkey".
func DerivePublicKey(privateKey string) (string, error) {
	cmd := exec.Command("wg", "pubkey")
	cmd.Stdin = strings.NewReader(privateKey)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("wg pubkey: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// BuildWgQuickConfig builds the contents of a wg-quick configuration file
// from the given InterfaceConfig.
func BuildWgQuickConfig(cfg *InterfaceConfig) string {
	var sb strings.Builder

	sb.WriteString("[Interface]\n")
	sb.WriteString(fmt.Sprintf("PrivateKey = %s\n", cfg.PrivateKey))
	sb.WriteString(fmt.Sprintf("Address = %s\n", cfg.Address))
	if cfg.ListenPort > 0 {
		sb.WriteString(fmt.Sprintf("ListenPort = %d\n", cfg.ListenPort))
	}

	for _, peer := range cfg.Peers {
		sb.WriteString("\n[Peer]\n")
		sb.WriteString(fmt.Sprintf("PublicKey = %s\n", peer.PublicKey))
		sb.WriteString(fmt.Sprintf("AllowedIPs = %s\n", peer.AllowedIPs))
		if peer.Endpoint != "" {
			sb.WriteString(fmt.Sprintf("Endpoint = %s\n", peer.Endpoint))
		}
	}

	return sb.String()
}

// SavePrivateKey writes the WireGuard private key to the given path with
// restrictive 0600 permissions.
func SavePrivateKey(path, key string) error {
	if err := os.WriteFile(path, []byte(key), 0600); err != nil {
		return fmt.Errorf("write private key: %w", err)
	}
	return nil
}

// LoadPrivateKey reads and trims whitespace from a WireGuard private key file.
func LoadPrivateKey(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read private key: %w", err)
	}
	return strings.TrimSpace(string(data)), nil
}

// Up brings up a WireGuard interface using wg-quick.
func Up(configPath string) error {
	cmd := exec.Command("wg-quick", "up", configPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Down tears down a WireGuard interface using wg-quick.
func Down(configPath string) error {
	cmd := exec.Command("wg-quick", "down", configPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Show runs "wg show" for the given interface name and returns its output.
func Show(interfaceName string) (string, error) {
	args := []string{"show"}
	if interfaceName != "" {
		args = append(args, interfaceName)
	}
	cmd := exec.Command("wg", args...)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("wg show: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}
