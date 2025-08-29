<img src="https://dev.rootstock.io/img/2_rootstock_logo_og.png" alt="RSK Logo" style="width:100%; height: auto;" />

# Rootstock Go CLI

A command-line interface (CLI) tool written in Go for interacting with the Rootstock (Rootstock) blockchain.  
This tool provides comprehensive functionality to connect to an Ethereum-compatible RPC endpoint and manage wallets, query balances, send transactions, and interact with the Rootstock network.

## Features

### Wallet Management
- **Create Wallet**: Generate new wallets with password protection
- **Import Wallet**: Import existing wallets using private keys
- **List Wallets**: View all available wallets with optional names
- **Export Wallet**: Export wallet private key to the console
- **Check Balance**: Query RBTC balance for any wallet address

### Transaction Operations
- **Send Transactions**: Transfer RBTC between wallets with configurable gas settings

### Security Features
- **Password Protection**: All wallets are encrypted with user-defined passwords
- **Secure Keystore**: Wallets are stored in encrypted keystore files
- **Private Key Management**: Secure handling of private keys with optional display

## Prerequisites

- Go 1.24.4 or higher
- Access to an Rootstock RPC endpoint

## Installation

### Option 1: Build from Source

1. Clone the repository:
```bash
git clone https://github.com/rsksmart/rsk-go-cli.git
cd rsk-go-cli
```

2. Build the application:
```bash
make build
```

Or build manually:
```bash
go build -o rsk-go-cli main.go
```

3. Make the binary executable:
```bash
chmod +x rsk-go-cli
```

### Option 2: Run Directly

You can also run the application directly without building:
```bash
go run main.go
```

## Environment Setup

### Required Environment Variables

Create a `.env` file in the project root with the following variables:

```bash
# RSK RPC endpoint (required)
RPC_URL=https://public-node.testnet.rsk.co
```

### RPC URL Options

You can use different Rootstock RPC endpoints:

- **Mainnet**: `https://public-node.rsk.co`
- **Testnet**: `https://public-node.testnet.rsk.co`

### Example .env File

```bash
# RSK Testnet
RPC_URL=https://public-node.testnet.rsk.co

# Or for Mainnet
# RPC_URL=https://public-node.rsk.co
```

## Usage

### Basic Commands

```bash
# Show help
./rsk-go-cli --help

# Show wallet commands
./rsk-go-cli wallet --help
```

### Wallet Management

#### Create a New Wallet
```bash
./rsk-go-cli wallet create
```

Create with private key display:
```bash
./rsk-go-cli wallet create --show-private-key
```

#### Import Existing Wallet
```bash
./rsk-go-cli wallet import --private-key 0xYOUR_PRIVATE_KEY
```

#### Import Wallet Private Key to Console
```bash
./rsk-go-cli wallet export -j --name "My Wallet"
```

```bash
./rsk-go-cli wallet export -j --address 0xWALLET_ADDRESS
```

#### List All Wallets
```bash
./rsk-go-cli wallet list
```

#### Check Wallet Balance
```bash
# By address
./rsk-go-cli wallet balance --address 0xWALLET_ADDRESS

# By wallet name
./rsk-go-cli wallet balance --name "My Wallet"
```

#### Transfer RBTC
```bash
# Basic transfer
./rsk-go-cli transfer --from-address 0xFROM_ADDRESS --to-address 0xTO_ADDRESS --amount 0.1

# Transfer with custom gas settings
./rsk-go-cli transfer --from-address 0xFROM_ADDRESS --to-address 0xTO_ADDRESS --amount 0.1 --gas-limit 50000 --gas-price 0.001

# Transfer using wallet names
./rsk-go-cli transfer --from-name "My Wallet" --to-address 0xTO_ADDRESS --amount 0.1

# Transfer with automatic gas price (recommended)
./rsk-go-cli transfer --from-address 0xFROM_ADDRESS --to-address 0xTO_ADDRESS --amount 0.1
```

### Command Options

#### Transfer Command Options
- `--from-address` or `-f`: Source wallet address
- `--from-name` or `-n`: Source wallet name
- `--to-address` or `-t`: Destination wallet address
- `--to-name`or `-m`: Destination wallet name
- `--amount`: Amount to send in RBTC (required)
- `--gas-limit` or `-g`: Gas limit (default: 21000 for simple transfers)
- `--gas-price`: Gas price in Gwei (optional, automatically uses network-suggested price if not specified). Gas price must be between 0.0001 and 0.1 Gwei.

#### Balance Command Options
- `--address` or `-a`: Wallet address to check
- `--name` or `-n`: Wallet name to check

## Development

### Running Tests
```bash
go test ./...
```

### Linting
```bash
make lint
```


## Gas Management

The CLI provides intelligent gas handling for transactions:

### **Gas Limit**
- **Default**: 21,000 gas units (standard for simple RBTC transfers)
- **Custom**: Set your own gas limit using `--gas-limit` flag
- **When to adjust**: Increase for complex transactions, smart contract interactions, or when you need more computational resources

### **Gas Price**
- **Automatic (Recommended)**: When `--gas-price` is not specified, the CLI automatically fetches the network's suggested gas price using `eth_gasPrice`
- **Manual**: Set your own gas price in Gwei using `--gas-price` flag
- **Network Optimization**: Automatic gas pricing ensures your transactions are processed efficiently without overpaying

### **Gas Cost Calculation**
- **Real-time Estimation**: Shows estimated gas cost in RBTC before transaction execution
- **Total Cost Display**: Displays the complete transaction cost (transfer amount + gas fees)
- **Balance Validation**: Automatically checks if you have sufficient balance to cover both the transfer amount and gas fees

### **Example Gas Scenarios**
```bash
# Let the network decide gas price (recommended for most users)
./rsk-go-cli wallet transfer --from-address 0x... --to-address 0x... --amount 0.1

# Set custom gas price (advanced users who want to control transaction priority)
./rsk-go-cli wallet transfer --from-address 0x... --to-address 0x... --amount 0.1 --gas-price 0.001

# Set custom gas limit for complex transactions
./rsk-go-cli wallet transfer --from-address 0x... --to-address 0x... --amount 0.1 --gas-limit 22000
```

## Security Considerations

- **Password Security**: Use strong, unique passwords for your wallets
- **Private Key Safety**: Never share your private keys or keystore files
- **Network Security**: Ensure you're connecting to legitimate Rootstock RPC endpoints
- **File Permissions**: The application creates a `.rsk-go-cli` directory in your home folder with restricted permissions


## Troubleshooting

### Common Issues

1. **RPC_URL not set**: Ensure your `.env` file contains the `RPC_URL` variable
2. **Connection errors**: Verify your RPC endpoint is accessible and correct
3. **Permission errors**: Check that the application has write permissions to your home directory
4. **Wallet not found**: Ensure the wallet address or name is correct
5. **Gas estimation failures**: If automatic gas pricing fails, try specifying `--gas-price` manually

### Getting Help

- Check the help command: `./rsk-go-cli --help`
- Review command-specific help: `./rsk-go-cli wallet --help`
- Ensure your `.env` file is properly configured

## Contributing

Please read [CONTRIBUTING.md](CONTRIBUTING.md) for details on our code of conduct and the process for submitting pull requests.

## License

This project is licensed under the terms specified in the [LICENSE](LICENSE) file.

## Support

For support and questions:
- Check the [Rootstock documentation](https://dev.rootstock.io/)
- Open an issue on this repository