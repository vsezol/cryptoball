package reporter

import "cryptoball/scanner"

type Report struct {
	Balances []BalanceResult
}

type BalanceResult struct {
	Address  string        `json:"address"`
	Chain    scanner.Chain `json:"chain"`
	Balance  float64       `json:"balance"`
	RawValue int64         `json:"raw_value"`
	Error    string        `json:"error,omitempty"`
}

type Reporter interface {
	Report(report *Report) error
}

func BalanceToResult(b *scanner.Balance) BalanceResult {
	return BalanceResult{
		Address:  b.Address,
		Chain:    b.Chain,
		Balance:  b.Balance,
		RawValue: b.RawValue,
	}
}

func ErrorResult(chain scanner.Chain, address string, err error) BalanceResult {
	return BalanceResult{
		Address: address,
		Chain:   chain,
		Error:   err.Error(),
	}
}
