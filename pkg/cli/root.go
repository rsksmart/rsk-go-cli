// Package cli implements the command-line interface
package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	// Global flags
	keysDir  string
	logLevel int
	
	// Version information
	version = "0.1.0"
	commit  = "dev"
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "rsk-zk-cli",
	Short: "Rootstock ZK-SNARK SDK CLI",
	Long: `A production-grade CLI for generating and verifying Zero-Knowledge proofs
on the Rootstock blockchain. Supports confidential transfers, identity verification,
and private voting.`,
	SilenceUsage: true,
}

// Execute runs the root command
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Global persistent flags
	rootCmd.PersistentFlags().StringVar(&keysDir, "keys-dir", "zk/keys",
		"Directory containing circuit proving/verifying keys")
	rootCmd.PersistentFlags().IntVar(&logLevel, "log-level", 1,
		"Log level: 0=off, 1=info, 2=debug")
	
	// Add subcommands
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(zkCmd)
}

// versionCmd prints version information
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("rsk-zk-cli version %s\n", version)
		fmt.Printf("commit: %s\n", commit)
	},
}
