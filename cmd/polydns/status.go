package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show mesh status",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("polydns status: daemon not running")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
