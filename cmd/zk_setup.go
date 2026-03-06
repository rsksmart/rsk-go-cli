package cmd

import (
	"fmt"
	"log"

	"github.com/rsksmart/rsk-go-cli/pkg/zk/circuits"
	"github.com/spf13/cobra"
)

var setupCmd = &cobra.Command{
	Use:   "setup",
	Short: "Setup ZK circuit",
	Long:  `Initialize and setup zero-knowledge circuits for proof generation`,
	Run: func(cmd *cobra.Command, args []string) {
		circuit, _ := cmd.Flags().GetString("circuit")
		outputDir, _ := cmd.Flags().GetString("out")

		if circuit == "" || outputDir == "" {
			log.Fatal("Circuit type and output directory are required")
		}

		err := circuits.SetupCircuit(circuit, outputDir)
		if err != nil {
			log.Fatal("Failed to setup circuit:", err)
		}

		fmt.Printf("Circuit %s setup complete. Keys saved to %s\n", circuit, outputDir)
	},
}

func init() {
	zkCmd.AddCommand(setupCmd)
	setupCmd.Flags().String("circuit", "", "Circuit type (identity|transfer|vote)")
	setupCmd.Flags().String("out", "", "Output directory for keys")
	setupCmd.MarkFlagRequired("circuit")
	setupCmd.MarkFlagRequired("out")
}