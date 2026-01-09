package config

import (
	"encoding/json"
	"fmt"
	"os"

	"cryptoball/scanner"
)

type Wallet struct {
	Chain   scanner.Chain `json:"chain"`
	Address string        `json:"address"`
}

type Config struct {
	Wallets []Wallet `json:"wallets"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &cfg, nil
}

func (c *Config) GetWalletsByChain(chain scanner.Chain) []Wallet {
	var wallets []Wallet
	for _, w := range c.Wallets {
		if w.Chain == chain {
			wallets = append(wallets, w)
		}
	}
	return wallets
}
