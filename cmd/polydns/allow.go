package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/slumber1122/polydns/internal/config"
)

var allowCmd = &cobra.Command{
	Use:   "allow <wallet-address>",
	Short: "Add a wallet address to the allow list",
	Args:  cobra.ExactArgs(1),
	RunE:  runAllow,
}

func init() {
	rootCmd.AddCommand(allowCmd)
}

func runAllow(cmd *cobra.Command, args []string) error {
	walletAddr := args[0]
	cfgPath, err := getConfigPath()
	if err != nil {
		return err
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	cfg.ACL.Allow = append(cfg.ACL.Allow, walletAddr)

	// Rewrite the config file
	cfgContent := fmt.Sprintf(`[identity]
wallet_address = "%s"
key_file = "%s"

[node]
name = "%s"

[bootstrap]
nodes = [
    %s,
]

[acl]
allow = [
    %s,
]

[dns]
domain = "%s"
`,
		cfg.Identity.WalletAddress,
		cfg.Identity.KeyFile,
		cfg.Node.Name,
		formatStrings(cfg.Bootstrap.Nodes),
		formatStrings(cfg.ACL.Allow),
		cfg.DNS.Domain,
	)

	if err := os.WriteFile(cfgPath, []byte(cfgContent), 0644); err != nil {
		return fmt.Errorf("save config: %w", err)
	}

	fmt.Printf("Added %s to allow list\n", walletAddr)
	return nil
}

func formatStrings(items []string) string {
	result := ""
	for i, item := range items {
		if i > 0 {
			result += ",\n    "
		}
		result += fmt.Sprintf("%q", item)
	}
	return result
}
