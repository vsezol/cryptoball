package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"cryptoball/config"
	"cryptoball/reporter"
	"cryptoball/scanner"
	"cryptoball/scanner/btc"
)

func main() {
	configPath := flag.String("config", "config.json", "path to config file")
	chainFilter := flag.String("chain", "", "filter by chain (e.g., BTC, ETH)")
	outputFile := flag.String("output", "", "export report to JSON file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	registry := scanner.NewRegistry()
	registry.Register(btc.New())

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	wallets := cfg.Wallets
	if *chainFilter != "" {
		chain, err := scanner.ParseChain(*chainFilter)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			fmt.Fprintf(os.Stderr, "Supported chains: %v\n", scanner.AllChains())
			os.Exit(1)
		}
		wallets = cfg.GetWalletsByChain(chain)
	}

	if len(wallets) == 0 {
		fmt.Println("No wallets found in config")
		return
	}

	report := &reporter.Report{}

	for _, wallet := range wallets {
		s, err := registry.Get(wallet.Chain)
		if err != nil {
			report.Balances = append(report.Balances, reporter.ErrorResult(wallet.Chain, wallet.Address, err))
			continue
		}

		balance, err := s.GetBalance(ctx, wallet.Address)
		if err != nil {
			report.Balances = append(report.Balances, reporter.ErrorResult(wallet.Chain, wallet.Address, err))
			continue
		}

		report.Balances = append(report.Balances, reporter.BalanceToResult(balance))
	}

	var rep reporter.Reporter
	if *outputFile != "" {
		rep = reporter.NewFileReporter(*outputFile)
	} else {
		rep = reporter.NewConsoleReporter()
	}

	if err := rep.Report(report); err != nil {
		fmt.Fprintf(os.Stderr, "Error generating report: %v\n", err)
		os.Exit(1)
	}

	if *outputFile != "" {
		fmt.Printf("Report saved to %s\n", *outputFile)
	}
}
