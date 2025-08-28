package cmd

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"log"
	"math/big"
	"os"
	"regexp"
	"strings"

	"github.com/rsksmart/rsk-go-cli/pkg/constants"
	"github.com/rsksmart/rsk-go-cli/pkg/keystoreutil"
	"github.com/rsksmart/rsk-go-cli/pkg/walletmeta"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/spf13/cobra"
)

// validatePrivateKey validates the private key format and basic security
func validatePrivateKey(privateKeyHex string) error {
	// Remove 0x prefix if present
	cleanKey := strings.TrimPrefix(privateKeyHex, "0x")

	// Check if it's a valid hex string
	if len(cleanKey) != 64 {
		return fmt.Errorf("private key must be exactly 64 hex characters (32 bytes)")
	}

	// Validate hex format
	if _, err := hex.DecodeString(cleanKey); err != nil {
		return fmt.Errorf("private key must be a valid hexadecimal string")
	}

	// Check for all zeros (extremely weak key)
	if cleanKey == strings.Repeat("0", 64) {
		return fmt.Errorf("private key cannot be all zeros")
	}

	// Check for all ones (extremely weak key)
	if cleanKey == strings.Repeat("f", 64) {
		return fmt.Errorf("private key cannot be all ones")
	}

	return nil
}

// validatePrivateKeyStrength validates the cryptographic strength of the private key
func validatePrivateKeyStrength(privateKeyBytes []byte) error {
	// Check if key is zero
	zeroKey := make([]byte, 32)
	if strings.EqualFold(hex.EncodeToString(privateKeyBytes), hex.EncodeToString(zeroKey)) {
		return fmt.Errorf("private key cannot be zero")
	}

	// Check if key is too small (less than curve order)
	keyInt := new(big.Int).SetBytes(privateKeyBytes)
	curveOrder := crypto.S256().Params().N

	if keyInt.Cmp(big.NewInt(0)) <= 0 || keyInt.Cmp(curveOrder) >= 0 {
		return fmt.Errorf("private key must be between 1 and the curve order")
	}

	// Check for known weak keys (very small values)
	if keyInt.Cmp(big.NewInt(1000)) <= 0 {
		return fmt.Errorf("private key is too small and may be insecure")
	}

	return nil
}

// checkDuplicateAddress checks if a wallet address already exists
func checkDuplicateAddress(address string) error {
	// Check if keystore file already exists for this address
	keystorePath, err := keystoreutil.FindKeystoreFile(constants.KeystoreDir, address)
	if err == nil && keystorePath != "" {
		return fmt.Errorf("wallet with address %s already exists", address)
	}

	return nil
}

// validatePasswordImport validates the password meets security requirements
func validatePasswordImport(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters long")
	}
	if len(password) > 128 {
		return fmt.Errorf("password must be less than 128 characters")
	}

	// Check for common weak passwords
	weakPasswords := []string{"password", "123456", "qwerty", "admin", "letmein"}
	lowerPassword := strings.ToLower(password)
	for _, weak := range weakPasswords {
		if lowerPassword == weak {
			return fmt.Errorf("password is too common, please choose a stronger password")
		}
	}

	return nil
}

// validateAndCreateDirectoryImport validates and creates the wallet directory
func validateAndCreateDirectoryImport(dir string) error {
	// Check if directory exists and has proper permissions
	if info, err := os.Stat(dir); err == nil {
		if !info.IsDir() {
			return fmt.Errorf("path exists but is not a directory: %s", dir)
		}
		// Check if directory is writable
		if info.Mode().Perm()&0200 == 0 {
			return fmt.Errorf("directory is not writable: %s", dir)
		}
	}

	// Create directory with proper permissions
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	return nil
}

// validateWalletNameImport validates the wallet name format
func validateWalletNameImport(name string) error {
	if len(name) < 1 {
		return fmt.Errorf("wallet name cannot be empty")
	}
	if len(name) > 50 {
		return fmt.Errorf("wallet name must be less than 50 characters")
	}

	// Check for valid characters (alphanumeric, spaces, hyphens, underscores)
	validNameRegex := regexp.MustCompile(`^[a-zA-Z0-9\s\-_]+$`)
	if !validNameRegex.MatchString(name) {
		return fmt.Errorf("wallet name contains invalid characters. Use only letters, numbers, spaces, hyphens, and underscores")
	}

	// Check for leading/trailing whitespace
	if strings.TrimSpace(name) != name {
		return fmt.Errorf("wallet name cannot start or end with whitespace")
	}

	return nil
}

// checkDuplicateNameImport checks if a wallet name already exists
func checkDuplicateNameImport(name string) error {
	names, err := walletmeta.GetAllNames()
	if err != nil {
		return fmt.Errorf("failed to check for duplicate names: %w", err)
	}

	// Check if name already exists
	for _, existingName := range names {
		if strings.EqualFold(existingName, name) {
			return fmt.Errorf("wallet name '%s' already exists", name)
		}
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
		if err := validatePrivateKey(importPrivateKeyHex); err != nil {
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
		if err := validatePrivateKeyStrength(privateKeyBytes); err != nil {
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
		if err := validatePasswordImport(password); err != nil {
			log.Fatalf("Password validation failed: %v", err)
		}

		// 9. Validate and create wallet directory
		walletDir := constants.KeystoreDir
		if err := validateAndCreateDirectoryImport(walletDir); err != nil {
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
			if err := validateWalletNameImport(name); err != nil {
				log.Fatalf("Wallet name validation failed: %v", err)
			}

			// Check for duplicate names
			if err := checkDuplicateNameImport(name); err != nil {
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
