package btc

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"cryptoball/scanner"
)

const (
	satoshiPerBTC = 100_000_000
	apiBaseURL    = "https://blockstream.info/api"
)

type BTCScanner struct {
	client *http.Client
}

func New() *BTCScanner {
	return &BTCScanner{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (s *BTCScanner) Chain() scanner.Chain {
	return scanner.ChainBTC
}

type addressInfo struct {
	Address      string `json:"address"`
	ChainStats   stats  `json:"chain_stats"`
	MempoolStats stats  `json:"mempool_stats"`
}

type stats struct {
	FundedTxoSum int64 `json:"funded_txo_sum"`
	SpentTxoSum  int64 `json:"spent_txo_sum"`
}

func (s *BTCScanner) GetBalance(ctx context.Context, address string) (*scanner.Balance, error) {
	url := fmt.Sprintf("%s/address/%s", apiBaseURL, address)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch balance: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var info addressInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Calculate confirmed balance
	confirmedBalance := info.ChainStats.FundedTxoSum - info.ChainStats.SpentTxoSum

	// Add unconfirmed (mempool) balance
	unconfirmedBalance := info.MempoolStats.FundedTxoSum - info.MempoolStats.SpentTxoSum

	totalSatoshi := confirmedBalance + unconfirmedBalance
	balanceBTC := float64(totalSatoshi) / satoshiPerBTC

	return &scanner.Balance{
		Address:  address,
		Chain:    scanner.ChainBTC,
		Balance:  balanceBTC,
		RawValue: totalSatoshi,
	}, nil
}
