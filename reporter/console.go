package reporter

import (
	"fmt"
	"io"
	"os"
)

type ConsoleReporter struct {
	out io.Writer
}

func NewConsoleReporter() *ConsoleReporter {
	return &ConsoleReporter{out: os.Stdout}
}

func (r *ConsoleReporter) Report(report *Report) error {
	r.printHeader()

	for _, result := range report.Balances {
		r.printResult(result)
	}

	return nil
}

func (r *ConsoleReporter) printHeader() {
	fmt.Fprintln(r.out)
}

func (r *ConsoleReporter) printResult(result BalanceResult) {
	if result.Error != "" {
		fmt.Fprintf(r.out, "[%s] %s: %s\n", result.Chain, result.Address, result.Error)
		return
	}

	fmt.Fprintf(r.out, "[%s] %s\n", result.Chain, result.Address)
	fmt.Fprintf(r.out, "   Balance: %.8f %s\n", result.Balance, result.Chain)
	fmt.Fprintln(r.out)
}
