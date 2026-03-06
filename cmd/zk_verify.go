package cmd

import (
	"fmt"
	"log"

	"github.com/rsksmart/rsk-go-cli/pkg/zk/sdk"
	"github.com/spf13/cobra"
)

var verifyCmd = &cobra.Command{
	Use:   "verify",
	Short: "Verify ZK proof",
	Long:  `Verify a zero-knowledge proof against the specified circuit`,
	Run: func(cmd *cobra.Command, args []string) {
		circuit, _ := cmd.Flags().GetString("circuit")
		proofFile, _ := cmd.Flags().GetString("proof")
		publicFile, _ := cmd.Flags().GetString("public")

		if circuit == "" || proofFile == "" || publicFile == "" {
			log.Fatal("Circuit, proof file, and public file are required")
		}

		keys, err := sdk.LoadKeys(fmt.Sprintf("zk/keys/%s", circuit))
		if err != nil {
			log.Fatal("Failed to load keys:", err)
		}

		valid, err := sdk.VerifyProofFromFiles(keys, circuit, proofFile, publicFile)
		if err != nil {
			log.Fatal("Failed to verify proof:", err)
		}

		if valid {
			fmt.Println("Proof is valid")
		} else {
			fmt.Println("Proof is invalid")
		}
	},
}

func init() {
	zkCmd.AddCommand(verifyCmd)
	verifyCmd.Flags().String("circuit", "", "Circuit type (identity|transfer|vote)")
	verifyCmd.Flags().String("proof", "", "Path to proof file")
	verifyCmd.Flags().String("public", "", "Path to public input file")
	verifyCmd.MarkFlagRequired("circuit")
	verifyCmd.MarkFlagRequired("proof")
	verifyCmd.MarkFlagRequired("public")
}