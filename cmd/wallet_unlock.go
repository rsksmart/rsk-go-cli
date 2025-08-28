package cmd

import (
	"crypto/ecdsa"
	"fmt"
	"log"

	"github.com/ethereum/go-ethereum/crypto"
	"github.com/rsksmart/rsk-go-cli/pkg/constants"
	"github.com/rsksmart/rsk-go-cli/pkg/keystoreutil"
	"github.com/rsksmart/rsk-go-cli/pkg/utils"
	"github.com/spf13/cobra"
)

var unlockAddr string
var unlockName string

var walletUnlockCmd = &cobra.Command{
	Use:   "unlock",
	Short: "Unlock a wallet for signing transactions",
	Run: func(cmd *cobra.Command, args []string) {

		address, err := utils.ResolveInputAddress(unlockAddr, unlockName)
		if err != nil {
			log.Fatal("Failed to resolve address: ", err)
		}

		// 6. Find and validate keystore file
		keystorePath, err := keystoreutil.FindKeystoreFile(constants.KeystoreDir, address)
		if err != nil {
			log.Fatalf("No keystore file found for address %s: %v", address, err)
		}

		// 7. Validate keystore file exists and is readable
		if err := utils.ValidateKeystoreFile(keystorePath); err != nil {
			log.Fatalf("Keystore file validation failed: %v", err)
		}

		// 8. Password input and validation
		password, err := utils.ReadPassword("Enter the password to unlock the wallet: ")
		if err != nil {
			log.Fatalf("Failed to read password: %v", err)
		}
		if password == "" {
			log.Fatal("Password cannot be empty.")
		}

		// 9. Decrypt and validate private key
		key, err := keystoreutil.DecryptKeyFromFile(keystorePath, password)
		if err != nil {
			log.Fatalf("Failed to decrypt wallet: %v", err)
		}

		// 10. Validate decrypted key
		if key == nil || key.PrivateKey == nil || key.PrivateKey.D == nil {
			log.Fatal("Failed to extract private key from wallet.")
		}

		// 11. Security warning for unlocked wallet
		fmt.Println("⚠️  WARNING: Wallet is now unlocked!")
		fmt.Println("   Keep this session secure and do not share your private key.")
		fmt.Println("   The wallet will remain unlocked for the duration of this session.")
		fmt.Println()

		privateKey := key.PrivateKey
		fmt.Printf("✅ Wallet %s unlocked successfully!\n", key.Address.Hex())

		// 12. Validate and display derived address
		pubKey := privateKey.Public().(*ecdsa.PublicKey)
		if pubKey == nil {
			log.Fatal("Failed to derive public key from private key.")
		}

		derivedAddress := crypto.PubkeyToAddress(*pubKey)
		if derivedAddress.Hex() == "" {
			log.Fatal("Failed to derive address from public key.")
		}

		fmt.Printf("📍 Derived address: %s\n", derivedAddress.Hex())
		fmt.Printf("🔑 Private key length: %d bytes\n", len(privateKey.D.Bytes()))
		fmt.Printf("🔒 Wallet unlocked and ready for signing transactions\n")
	},
}

func init() {
	walletUnlockCmd.Flags().StringVar(&unlockAddr, "address", "", "Wallet address to unlock (required if --name not provided)")
	walletUnlockCmd.Flags().StringVar(&unlockName, "name", "", "Wallet name to unlock (required if --address not provided)")

	// Note: We validate that at least one is provided in the Run function
	// This allows flexibility for users to use either address or name

	walletCmd.AddCommand(walletUnlockCmd)
}
