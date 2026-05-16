package config

import (
	"github.com/BurntSushi/toml"
)

type Config struct {
	Identity  IdentityConfig  `toml:"identity"`
	Node      NodeConfig      `toml:"node"`
	Bootstrap BootstrapConfig `toml:"bootstrap"`
	ACL       ACLConfig       `toml:"acl"`
	DNS       DNSConfig       `toml:"dns"`
}

type IdentityConfig struct {
	WalletAddress string `toml:"wallet_address"`
	KeyFile       string `toml:"key_file"`
}

type NodeConfig struct {
	Name string `toml:"name"`
}

type BootstrapConfig struct {
	Nodes []string `toml:"nodes"`
}

type ACLConfig struct {
	Allow []string `toml:"allow"`
}

type DNSConfig struct {
	Domain string `toml:"domain"`
}

func DefaultConfig() *Config {
	return &Config{
		DNS: DNSConfig{
			Domain: "poly",
		},
	}
}

func Load(path string) (*Config, error) {
	data := DefaultConfig()
	_, err := toml.DecodeFile(path, data)
	if err != nil {
		return nil, err
	}
	return data, nil
}