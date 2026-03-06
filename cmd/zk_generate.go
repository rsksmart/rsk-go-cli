package cmd

import (
	"fmt"
	"log"

	"github.com/rsksmart/rsk-go-cli/pkg/zk/sdk"
	"github.com/spf13/cobra"
)

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate ZK proof",
	Long:  `Generate a zero-knowledge proof for the specified circuit`,
	Run: func(cmd *cobra.Command, args []string) {
		circuit, _ := cmd.Flags().GetString("circuit")
		witnessFile, _ := cmd.Flags().GetString("witness")
		publicFile, _ := cmd.Flags().GetString("public")

		if circuit == "" || witnessFile == "" || publicFile == "" {
			log.Fatal("Circuit, witness file, and public file are required")
		}

		keys, err := sdk.LoadKeys(fmt.Sprintf("zk/keys/%s", circuit))
		if err != nil {
			log.Fatal("Failed to load keys:", err)
		}

		proof, err := sdk.GenerateProofFromFiles(keys, circuit, publicFile, witnessFile)
		if err != nil {
			log.Fatal("Failed to generate proof:", err)
		}

		fmt.Printf("Proof generated: %s\n", proof)
	},
}

func init() {
	zkCmd.AddCommand(generateCmd)
	generateCmd.Flags().String("circuit", "", "Circuit type (identity|transfer|vote)")
	generateCmd.Flags().String("witness", "", "Path to witness input file")
	generateCmd.Flags().String("public", "", "Path to public input file")
	generateCmd.MarkFlagRequired("circuit")
	generateCmd.MarkFlagRequired("witness")
	generateCmd.MarkFlagRequired("public")
}