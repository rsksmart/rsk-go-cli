package cmd

import (
	"github.com/spf13/cobra"
)

// zkCmd represents the zk command
var zkCmd = &cobra.Command{
	Use:   "zk",
	Short: "Zero-knowledge proof operations",
	Long: `Perform zero-knowledge proof operations including circuit setup,
proof generation, verification, and on-chain bridging.`,
}

func init() {
	rootCmd.AddCommand(zkCmd)
}