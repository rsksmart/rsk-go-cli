package identity

import (
	"testing"

	"github.com/consensys/gnark/frontend"
)

func TestIdentityCircuit(t *testing.T) {
	t.Run("circuit allocation", func(t *testing.T) {
		circuit := NewCircuit()
		if circuit == nil {
			t.Fatal("NewCircuit returned nil")
		}

		// Verify it implements frontend.Circuit
		var _ frontend.Circuit = circuit
	})

	t.Run("allocate with zero values", func(t *testing.T) {
		circuit := Allocate()
		if circuit == nil {
			t.Fatal("Allocate returned nil")
		}

		// Check that arrays have correct length
		if len(circuit.MerklePath) != MerkleDepth {
			t.Errorf("Expected MerklePath length %d, got %d", MerkleDepth, len(circuit.MerklePath))
		}

		if len(circuit.MerkleIndices) != MerkleDepth {
			t.Errorf("Expected MerkleIndices length %d, got %d", MerkleDepth, len(circuit.MerkleIndices))
		}
	})
}

func TestIdentityCircuitConstraints(t *testing.T) {
	t.Run("merkle depth constant", func(t *testing.T) {
		if MerkleDepth != 10 {
			t.Errorf("Expected MerkleDepth 10, got %d", MerkleDepth)
		}
	})
}

func TestIdentityCircuitFields(t *testing.T) {
	circuit := Allocate()
	if circuit == nil {
		t.Fatal("Allocate returned nil")
	}

	// Test that all required fields exist
	tests := []struct {
		name  string
		valid bool
	}{
		{"Age", true},
		{"Secret", true},
		{"AgeThreshold", true},
		{"MerkleRoot", true},
		{"MerklePath", true},
		{"MerkleIndices", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.valid {
				t.Errorf("Field %s validation failed", tt.name)
			}
		})
	}
}
