package cmd

import (
	"fmt"
	"log"

	"github.com/rsksmart/rsk-go-cli/pkg/zk/bridge"
	"github.com/spf13/cobra"
)

var bridgeCmd = &cobra.Command{
	Use:   "bridge",
	Short: "Bridge ZK proofs to blockchain",
	Long:  `Submit verified ZK proofs to smart contracts on the blockchain`,
	Run: func(cmd *cobra.Command, args []string) {
		proofFile, _ := cmd.Flags().GetString("proof")
		contractAddr, _ := cmd.Flags().GetString("contract")

		if proofFile == "" || contractAddr == "" {
			log.Fatal("Proof file and contract address are required")
		}

		err := bridge.SubmitProof(proofFile, contractAddr)
		if err != nil {
			log.Fatal("Failed to bridge proof:", err)
		}

		fmt.Println("Proof successfully bridged to blockchain")
	},
}

func init() {
	zkCmd.AddCommand(bridgeCmd)
	bridgeCmd.Flags().String("proof", "", "Path to proof file")
	bridgeCmd.Flags().String("contract", "", "Contract address")
	bridgeCmd.MarkFlagRequired("proof")
	bridgeCmd.MarkFlagRequired("contract")
}