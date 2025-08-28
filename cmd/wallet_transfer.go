package cmd

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"os"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/rsksmart/rsk-go-cli/pkg/constants"
	"github.com/rsksmart/rsk-go-cli/pkg/keystoreutil"
	"github.com/rsksmart/rsk-go-cli/pkg/utils"
	"github.com/spf13/cobra"
)

var fromAddr string
var fromName string
var toAddr string
var toName string
var transferAmount float64
var gasLimit uint64
var gasPriceGwei float64

var walletTransferCmd = &cobra.Command{
	Use:   "transfer",
	Short: "Transfer RBTC from one wallet to another",
	Run: func(cmd *cobra.Command, args []string) {

		if fromAddr == "" && fromName == "" {
			log.Fatal("You must provide either --from-address or --from-name flag to transfer funds.")
		}

		// 1. Validate destination address
		if toAddr == "" && toName == "" {
			log.Fatal("You must provide either --to-address or --to-name flag for the destination.")
		}

		// 2. Validate amount
		if transferAmount <= 0 {
			log.Fatal("Amount must be greater than 0.")
		}
		if transferAmount > 1000000 { // Reasonable upper bound
			log.Fatal("Amount is unreasonably high. Please check your input.")
		}

		// 3. Validate gas price
		if gasPriceGwei > 0 && (gasPriceGwei < 0.1 || gasPriceGwei > 1000000) {
			log.Fatal("Gas price must be between 0.1 and 1,000,000 Gwei.")
		}

		// 4. Validate gas limit
		if gasLimit > 30000000 { // 30M gas limit
			log.Fatal("Gas limit is unreasonably high.")
		}

		// 5. Check for self-transfer
		if fromAddr == toAddr || (fromName != "" && fromName == toName) {
			log.Fatal("Cannot transfer to the same wallet.")
		}

		// 6. Validate addresses are different after resolution
		resolvedFrom := utils.ResolveAddressOrName(fromAddr, fromName)
		resolvedTo := utils.ResolveAddressOrName(toAddr, toName)
		if resolvedFrom == resolvedTo {
			log.Fatal("Source and destination addresses cannot be the same.")
		}

		address := resolvedFrom

		keystorePath, err := keystoreutil.FindKeystoreFile(constants.KeystoreDir, address)

		if err != nil {
			log.Fatalf("No keystore file found for address %s: %v", address, err)
		}

		password, err := utils.ReadPassword(("Enter the password to unlock the wallet: "))
		if err != nil {
			log.Fatalf("Failed to read password: %v", err)
		}
		if password == "" {
			log.Fatal("Password cannot be empty.")
		}

		key, err := keystoreutil.DecryptKeyFromFile(keystorePath, password)
		if err != nil {
			log.Fatalf("Failed to decrypt wallet: %v", err)
		}

		toAddr = resolvedTo

		fmt.Printf("toAddr: %s\n", toAddr)

		fmt.Printf("Transferring %.18f RBTC from %s to %s with gas limit %d and gas price %g Gwei\n",
			transferAmount, key.Address.Hex(), toAddr, gasLimit, gasPriceGwei)

		// fmt.Printf("Balance for address %s: %s RBTC\n", address, balanceInRBTC.Text('f', 18))

		rpcURL := os.Getenv("RPC_URL")
		if rpcURL == "" {
			log.Fatal("RPC_URL environment variable is not set.")
		}

		client, err := ethclient.Dial(rpcURL)
		if err != nil {
			log.Fatalf("Failed to connect to RSK node: %v", err)
		}
		defer client.Close()

		// 7. Check balance before proceeding
		balance, err := client.BalanceAt(context.Background(), key.Address, nil)
		if err != nil {
			log.Fatalf("Failed to get wallet balance: %v", err)
		}

		amountWei := utils.RBTCToWei(transferAmount)

		// Estimate gas cost
		var estimatedGasCost *big.Int
		if gasPriceGwei > 0 {
			estimatedGasCost = big.NewInt(int64(gasPriceGwei * 1e9 * float64(gasLimit)))
		} else {
			// We'll get the actual gas price later, but estimate with a reasonable value
			estimatedGasCost = big.NewInt(20 * 1e9 * int64(gasLimit)) // 20 Gwei estimate
		}

		totalCost := new(big.Int).Add(amountWei, estimatedGasCost)
		if balance.Cmp(totalCost) < 0 {
			log.Fatalf("Insufficient balance. Required: %s wei, Available: %s wei", totalCost.String(), balance.String())
		}

		ctx := context.Background()
		nonce, err := client.PendingNonceAt(ctx, key.Address)
		if err != nil {
			log.Fatalf("Failed to get nonce: %v", err)
		}

		var gasPrice *big.Int
		if gasPriceGwei > 0 {
			// Additional validation to prevent overflow
			if gasPriceGwei > 1e12 { // 1,000,000 Gwei = 1 ETH
				log.Fatal("Gas price is unreasonably high and could cause overflow.")
			}
			gasPrice = big.NewInt(int64(gasPriceGwei * 1e9)) // Convert Gwei to wei
		} else {
			gasPrice, err = client.SuggestGasPrice(ctx)
			if err != nil {
				log.Fatalf("Failed to suggest gas price: %v", err)
			}
		}

		if gasLimit == 0 {
			gasLimit = 21000 // Default gas limit for a simple transfer
		}

		tx := types.NewTransaction(
			nonce,
			common.HexToAddress(toAddr),
			amountWei,
			gasLimit,
			gasPrice,
			nil)

		chainID, err := client.ChainID(ctx)
		if err != nil {
			log.Fatalf("Failed to get chain ID: %v", err)
		}

		signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), key.PrivateKey)
		if err != nil {
			log.Fatalf("Failed to sign transaction: %v", err)
		}

		err = client.SendTransaction(ctx, signedTx)
		if err != nil {
			log.Fatalf("Failed to send transaction: %v", err)
		}
		fmt.Printf("Transaction sent successfully! Tx Hash: %s\n", signedTx.Hash().Hex())
	},
}

func init() {
	walletTransferCmd.Flags().StringVarP(&fromAddr, "from-address", "f", "", "Wallet address to transfer from")
	walletTransferCmd.Flags().StringVarP(&fromName, "from-name", "n", "", "Wallet address name to transfer from")
	walletTransferCmd.Flags().StringVarP(&toAddr, "to-address", "t", "", "Wallet address to transfer to (required)")
	walletTransferCmd.Flags().StringVarP(&toName, "to-name", "m", "", "Wallet address name to transfer to")
	walletTransferCmd.Flags().Float64Var(&transferAmount, "amount", 0, "Amount to send in RBTC (required)")
	walletTransferCmd.Flags().Uint64VarP(&gasLimit, "gas-limit", "g", 21000, "Optional gas limit (default 21000)")
	walletTransferCmd.Flags().Float64Var(&gasPriceGwei, "gas-price", 0, "Gas price in Gwei (optional)")

	// Mark required flags
	walletTransferCmd.MarkFlagRequired("amount")
	// Note: We validate destination in the Run function to allow either to-address or to-name

	rootCmd.AddCommand(walletTransferCmd)
}
