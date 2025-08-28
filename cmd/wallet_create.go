package cmd

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"

	"github.com/rsksmart/rsk-go-cli/pkg/constants"
	"github.com/rsksmart/rsk-go-cli/pkg/walletmeta"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/spf13/cobra"
)

// validatePassword validates the password meets security requirements
func validatePassword(password string) error {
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

// validateAndCreateDirectory validates and creates the wallet directory
func validateAndCreateDirectory(dir string) error {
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

// validateWalletName validates the wallet name format
func validateWalletName(name string) error {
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

// checkDuplicateName checks if a wallet name already exists
func checkDuplicateName(name string) error {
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

// displayPrivateKey displays the private key for the given account
func displayPrivateKey(account *accounts.Account, password string) error {
	keyJSON, err := os.ReadFile(account.URL.Path)
	if err != nil {
		return fmt.Errorf("failed to read keystore file: %w", err)
	}

	key, err := keystore.DecryptKey(keyJSON, password)
	if err != nil {
		return fmt.Errorf("failed to decrypt keystore file: %w", err)
	}

	if key.PrivateKey == nil || key.PrivateKey.D == nil {
		return fmt.Errorf("failed to extract private key from keystore")
	}

	fmt.Println("Private Key in hex: ", "0x"+fmt.Sprintf("%x", key.PrivateKey.D.Bytes()))
	return nil
}

var showPrivateKey bool

var walletCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new wallet",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Creating new wallet...")
		reader := bufio.NewReader(os.Stdin)

		// 1. Password input and validation
		fmt.Print("Enter a password to encrypt your wallet: ")
		password, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal("Failed to read password input: ", err)
		}
		password = password[:len(password)-1] // Remove newline character

		// Validate password
		if err := validatePassword(password); err != nil {
			log.Fatal("Password validation failed: ", err)
		}

		// 2. Validate and create wallet directory
		walletDir := constants.KeystoreDir
		if err := validateAndCreateDirectory(walletDir); err != nil {
			log.Fatal("Directory validation failed: ", err)
		}

		// 3. Create keystore
		ks := keystore.NewKeyStore(walletDir, keystore.StandardScryptN, keystore.StandardScryptP)
		if ks == nil {
			log.Fatal("Failed to initialize keystore")
		}

		// 4. Create new account
		account, err := ks.NewAccount(password)
		if err != nil {
			log.Fatal("Failed to create wallet: ", err)
		}

		// 5. Validate account creation
		if account.Address.Hex() == "" {
			log.Fatal("Failed to create wallet: generated address is empty")
		}

		fmt.Println("New wallet created: ", account.Address.Hex())
		fmt.Println("Keystore file: ", account.URL.Path)

		// 6. Wallet naming with validation
		fmt.Print("Enter a name for this wallet (optional): ")
		name, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal("Failed to read wallet name: ", err)
		}
		name = name[:len(name)-1] // Remove newline character

		// Validate and set wallet name
		if name != "" {
			if err := validateWalletName(name); err != nil {
				log.Fatal("Wallet name validation failed: ", err)
			}

			// Check for duplicate names
			if err := checkDuplicateName(name); err != nil {
				log.Fatal("Duplicate name check failed: ", err)
			}

			err := walletmeta.SetName(account.Address.Hex(), name)
			if err != nil {
				log.Fatal("Failed to set wallet name: ", err)
			}
			fmt.Println("Wallet name set to: ", name)
		} else {
			fmt.Println("No name provided for the wallet.")
		}

		fmt.Println("Wallet created successfully!")

		// 7. Private key display (if requested)
		if showPrivateKey {
			if err := displayPrivateKey(&account, password); err != nil {
				log.Fatal("Failed to display private key: ", err)
			}
		}
	},
}

func init() {
	walletCreateCmd.Flags().BoolVarP(&showPrivateKey, "show-private-key", "p", false, "Display the private key after wallet creation (use with caution)")
	walletCmd.AddCommand(walletCreateCmd)
}
