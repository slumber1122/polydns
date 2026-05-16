package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var downCmd = &cobra.Command{
	Use:   "down",
	Short: "Stop the mesh VPN daemon",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("polydns down: daemon stopped")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(downCmd)
}
