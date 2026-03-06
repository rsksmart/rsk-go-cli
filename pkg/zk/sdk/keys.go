package sdk

import (
	"encoding/json"
	"fmt"
	"os"
)

// KeyPair holds proving and verifying keys for a circuit
type KeyPair struct {
	ProvingKey    []byte `json:"proving_key"`
	VerifyingKey  []byte `json:"verifying_key"`
	CircuitType   string `json:"circuit_type"`
	Meta          Meta   `json:"meta"`
}

// Meta contains circuit metadata
type Meta struct {
	Circuit   string `json:"circuit"`
	Version   string `json:"version"`
	Constraints int    `json:"constraints"`
	Curve     string `json:"curve"`
}

// LoadKeys loads key pair from directory
func LoadKeys(dir string) (*KeyPair, error) {
	// Load meta
	metaFile := fmt.Sprintf("%s/meta.json", dir)
	metaData, err := os.ReadFile(metaFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read meta file: %w", err)
	}

	var meta Meta
	if err := json.Unmarshal(metaData, &meta); err != nil {
		return nil, fmt.Errorf("failed to parse meta: %w", err)
	}

	// Load proving key
	provingKeyFile := fmt.Sprintf("%s/proving.key", dir)
	provingKey, err := os.ReadFile(provingKeyFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read proving key: %w", err)
	}

	// Load verifying key
	verifyingKeyFile := fmt.Sprintf("%s/verifying.key", dir)
	verifyingKey, err := os.ReadFile(verifyingKeyFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read verifying key: %w", err)
	}

	return &KeyPair{
		ProvingKey:   provingKey,
		VerifyingKey: verifyingKey,
		CircuitType:  meta.Circuit,
		Meta:         meta,
	}, nil
}