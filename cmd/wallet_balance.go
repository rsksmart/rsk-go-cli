package cmd

import (
	"fmt"
	"log"
	"os"

	"github.com/ethereum/go-ethereum/common"
	"github.com/rsksmart/rsk-go-cli/pkg/rsk"
	"github.com/rsksmart/rsk-go-cli/pkg/utils"
	"github.com/spf13/cobra"
)

// isValidEthereumAddress validates if a string is a valid Ethereum address format
func isValidEthereumAddress(address string) bool {
	return common.IsHexAddress(address)
}

var balanceAddr string
var balanceName string

var walletBalanceCmd = &cobra.Command{
	Use:   "balance",
	Short: "Check the RBTC balance of a wallet",
	Run: func(cmd *cobra.Command, args []string) {
		// 1. Validate that at least one identifier is provided
		if balanceAddr == "" && balanceName == "" {
			log.Fatal("You must provide either --address or --name flag to check wallet balance.")
		}

		// 2. Validate address format if provided directly
		if balanceAddr != "" {
			if !isValidEthereumAddress(balanceAddr) {
				log.Fatalf("Invalid Ethereum address format: %s", balanceAddr)
			}
		}

		// 3. Validate name if provided
		if balanceName != "" {
			if balanceName == "" || len(balanceName) > 100 {
				log.Fatal("Wallet name must be between 1 and 100 characters.")
			}
		}

		// 4. Validate RPC_URL environment variable
		rpcURL := os.Getenv("RPC_URL")
		if rpcURL == "" {
			log.Fatal("RPC_URL environment variable is not set. Please set it in your .env file.")
		}

		// 5. Resolve address and validate result
		address := utils.ResolveAddressOrName(balanceAddr, balanceName)
		if address == "" {
			log.Fatal("Failed to resolve wallet address. Please check your input.")
		}

		// 6. Additional validation of resolved address
		if !isValidEthereumAddress(address) {
			log.Fatalf("Resolved address is not a valid Ethereum address: %s", address)
		}

		fmt.Printf("Checking balance for address: %s\n", address)

		// 7. Get balance with timeout and error handling
		balance, err := rsk.GetBalance(address)
		if err != nil {
			log.Fatalf("Failed to get balance for address %s: %v", address, err)
		}

		// 8. Validate balance result
		if balance == nil {
			log.Fatal("Received nil balance from network. Please try again.")
		}

		balanceInRBTC := utils.WeiToRBTC(balance)

		fmt.Printf("Balance for address %s: %s RBTC\n", address, balanceInRBTC.Text('f', 18))
	},
}

func init() {
	walletBalanceCmd.Flags().StringVarP(&balanceAddr, "address", "a", "", "Wallet address to check balance (required if --name not provided)")
	walletBalanceCmd.Flags().StringVarP(&balanceName, "name", "n", "", "Wallet name to check balance (required if --address not provided)")

	// Note: We validate that at least one is provided in the Run function
	// This allows flexibility for users to use either address or name

	rootCmd.AddCommand(walletBalanceCmd)
}
