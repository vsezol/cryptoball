package scanner

import "context"

type Balance struct {
	Address  string
	Chain    Chain
	Balance  float64
	RawValue int64
}

type Scanner interface {
	Chain() Chain
	GetBalance(ctx context.Context, address string) (*Balance, error)
}
