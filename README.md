# 🔮 Cryptoball

> A sleek CLI tool for checking cryptocurrency wallet balances across multiple chains.

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go&logoColor=white)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

## ✨ Features

- 🪙 **Multi-chain support** — BTC now, ETH & SOL coming soon
- 📄 **JSON config** — manage all your wallets in one place
- 📊 **Export reports** — console output or JSON file
- ⚡ **Fast & lightweight** — no dependencies, pure Go

## 🚀 Quick Start

### Installation

```bash
git clone https://github.com/yourusername/cryptoball.git
cd cryptoball
go build -o cryptoball
```

### Configuration

Create a `config.json` file:

```json
{
  "wallets": [
    { "chain": "BTC", "address": "bc1q..." },
    { "chain": "ETH", "address": "0x..." },
    { "chain": "SOL", "address": "..." }
  ]
}
```

### Usage

```bash
# Check all wallets
./cryptoball

# Use custom config path
./cryptoball -config ~/my-wallets.json

# Filter by chain
./cryptoball -chain BTC

# Export to JSON file
./cryptoball -output report.json
```

## 📋 Example Output

```
[BTC] bc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh
   Balance: 1.23456789 BTC
```

## 🔗 Supported Chains

| Chain | Status | API Provider |
|-------|--------|--------------|
| BTC   | ✅ Ready | [Blockstream](https://blockstream.info) |
| ETH   | 🔜 Soon | — |
| SOL   | 🔜 Soon | — |

## 🔧 Adding New Chains

1. Create a new package under `scanner/<chain>/`
2. Implement the `scanner.Scanner` interface:

```go
type Scanner interface {
    Chain() Chain
    GetBalance(ctx context.Context, address string) (*Balance, error)
}
```

3. Register the scanner in `main.go`:

```go
registry.Register(eth.New())
registry.Register(sol.New())
```

## 📝 License

MIT © 2024
