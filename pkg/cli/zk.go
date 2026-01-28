package cli

import (
	"github.com/spf13/cobra"
)

// zkCmd is the parent command for all ZK operations
var zkCmd = &cobra.Command{
	Use:   "zk",
	Short: "Zero-Knowledge proof operations",
	Long: `Commands for generating and verifying Zero-Knowledge proofs,
and bridging proofs to the Rootstock blockchain.`,
}

func init() {
	// Add ZK subcommands
	zkCmd.AddCommand(generateCmd)
	zkCmd.AddCommand(verifyCmd)
	zkCmd.AddCommand(bridgeCmd)
	zkCmd.AddCommand(setupCmd)
}
