package cmd

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/rsksmart/rsk-go-cli/pkg/constants"
	"github.com/rsksmart/rsk-go-cli/pkg/keystoreutil"
	"github.com/rsksmart/rsk-go-cli/pkg/walletmeta"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/rsksmart/rsk-go-cli/pkg/utils"
	"github.com/spf13/cobra"
)

// checkDuplicateAddress checks if a wallet address already exists
func checkDuplicateAddress(address string) error {
	// Check if keystore file already exists for this address
	keystorePath, err := keystoreutil.FindKeystoreFile(constants.KeystoreDir, address)
	if err == nil && keystorePath != "" {
		return fmt.Errorf("wallet with address %s already exists", address)
	}

	return nil
}

var importPrivateKeyHex string

var walletImportCmd = &cobra.Command{
	Use:   "import",
	Short: "Import a wallet from an existing private key",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Importing wallet...")

		// 1. Validate private key flag is provided
		if importPrivateKeyHex == "" {
			log.Fatal("Missing --private-key flag")
		}

		// 2. Validate private key format and security
		if err := utils.ValidatePrivateKey(importPrivateKeyHex); err != nil {
			log.Fatalf("Private key validation failed: %v", err)
		}

		// 3. Decode and validate private key bytes
		privateKeyBytes, err := hex.DecodeString(strings.TrimPrefix(importPrivateKeyHex, "0x"))
		if err != nil {
			log.Fatalf("Invalid private key format: %v", err)
		}

		// 4. Validate private key length
		if len(privateKeyBytes) != 32 {
			log.Fatalf("Invalid private key length: expected 32 bytes, got %d bytes", len(privateKeyBytes))
		}

		// 5. Convert to ECDSA key and validate
		privateKey, err := crypto.ToECDSA(privateKeyBytes)
		if err != nil {
			log.Fatalf("Invalid private key: %v", err)
		}

		// 6. Validate private key is not zero or weak
		if err := utils.ValidatePrivateKeyStrength(privateKeyBytes); err != nil {
			log.Fatalf("Private key security validation failed: %v", err)
		}

		// 7. Generate address and check for duplicates
		address := crypto.PubkeyToAddress(privateKey.PublicKey)
		if err := checkDuplicateAddress(address.Hex()); err != nil {
			log.Fatalf("Duplicate address check failed: %v", err)
		}

		// 8. Password input and validation
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Enter a password to encrypt your wallet: ")
		password, err := reader.ReadString('\n')
		if err != nil {
			log.Fatalf("Failed to read password: %v", err)
		}
		password = password[:len(password)-1] // Remove newline character

		// Validate password
		if err := utils.ValidatePassword(password); err != nil {
			log.Fatalf("Password validation failed: %v", err)
		}

		// 9. Validate and create wallet directory
		walletDir := constants.KeystoreDir
		if err := utils.ValidateAndCreateDirectory(walletDir); err != nil {
			log.Fatalf("Directory validation failed: %v", err)
		}

		// 10. Create keystore and import wallet
		ks := keystore.NewKeyStore(walletDir, keystore.StandardScryptN, keystore.StandardScryptP)
		if ks == nil {
			log.Fatal("Failed to initialize keystore")
		}

		account, err := ks.ImportECDSA(privateKey, password)
		if err != nil {
			log.Fatalf("Failed to import private key: %v", err)
		}

		// 11. Validate account creation
		if account.Address.Hex() == "" {
			log.Fatal("Failed to import wallet: generated address is empty")
		}

		// 12. Wallet naming with validation
		fmt.Print("Enter a name for this wallet (optional): ")
		name, err := reader.ReadString('\n')
		if err != nil {
			log.Fatalf("Failed to read wallet name: %v", err)
		}
		name = name[:len(name)-1] // Remove newline character

		// Validate and set wallet name
		if name != "" {
			if err := utils.ValidateWalletName(name); err != nil {
				log.Fatalf("Wallet name validation failed: %v", err)
			}

			// Check for duplicate names
			if err := utils.CheckDuplicateWalletName(name); err != nil {
				log.Fatalf("Duplicate name check failed: %v", err)
			}

			err := walletmeta.SetName(account.Address.Hex(), name)
			if err != nil {
				log.Fatalf("Failed to set wallet name: %v", err)
			}
			fmt.Println("Wallet name set to: ", name)
		} else {
			fmt.Println("No name provided for the wallet.")
		}

		fmt.Println("✅ Wallet imported successfully: ", account.Address.Hex())
		fmt.Println("🔒 Remember to keep your private key secure!")
	},
}

func init() {
	walletImportCmd.Flags().StringVarP(&importPrivateKeyHex, "private-key", "k", "", "Private key in hex format to import (required)")
	walletCmd.AddCommand(walletImportCmd)
}
