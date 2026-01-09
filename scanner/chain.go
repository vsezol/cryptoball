package scanner

import (
	"encoding/json"
	"fmt"
)

type Chain string

const (
	ChainBTC Chain = "BTC"
	ChainETH Chain = "ETH"
	ChainSOL Chain = "SOL"
)

var supportedChains = map[Chain]bool{
	ChainBTC: true,
	ChainETH: true,
	ChainSOL: true,
}

func (c Chain) String() string {
	return string(c)
}

func (c Chain) IsValid() bool {
	return supportedChains[c]
}

func ParseChain(s string) (Chain, error) {
	chain := Chain(s)
	if !chain.IsValid() {
		return "", fmt.Errorf("unsupported chain: %s", s)
	}
	return chain, nil
}

func (c Chain) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(c))
}

func (c *Chain) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	chain := Chain(s)
	if !chain.IsValid() {
		return fmt.Errorf("unsupported chain: %s", s)
	}

	*c = chain
	return nil
}

func AllChains() []Chain {
	return []Chain{ChainBTC, ChainETH, ChainSOL}
}
