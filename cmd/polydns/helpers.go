package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func getPolydnsDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("get home dir: %w", err)
	}
	return filepath.Join(home, ".polydns"), nil
}

func getConfigPath() (string, error) {
	if configPath != "" {
		return configPath, nil
	}
	dir, err := getPolydnsDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.toml"), nil
}
