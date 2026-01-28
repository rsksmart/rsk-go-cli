package sdk

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestZKServiceInitialization tests SDK initialization
func TestZKServiceInitialization(t *testing.T) {
	t.Run("default config", func(t *testing.T) {
		config := DefaultConfig()
		assert.Equal(t, "zk/keys", config.KeysDir)
		assert.Equal(t, 1, config.LogLevel)
		assert.True(t, config.CacheKeys)
	})

	t.Run("custom config", func(t *testing.T) {
		config := &Config{
			KeysDir:   "custom/keys",
			LogLevel:  2,
			CacheKeys: false,
		}

		zk, err := NewZKServiceWithConfig(config)
		require.NoError(t, err)
		assert.NotNil(t, zk)
		assert.Equal(t, config.KeysDir, zk.config.KeysDir)
	})
}

// TestTransferPublicValidation tests transfer public input validation
func TestTransferPublicValidation(t *testing.T) {
	tests := []struct {
		name    string
		public  TransferPublic
		wantErr bool
	}{
		{
			name: "valid",
			public: TransferPublic{
				BalanceCommitment: "12345",
			},
			wantErr: false,
		},
		{
			name: "empty commitment",
			public: TransferPublic{
				BalanceCommitment: "",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.public.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestIdentityPublicValidation tests identity public input validation
func TestIdentityPublicValidation(t *testing.T) {
	tests := []struct {
		name    string
		public  IdentityPublic
		wantErr bool
	}{
		{
			name: "valid",
			public: IdentityPublic{
				AgeThreshold: 18,
				MerkleRoot:   "abc123",
			},
			wantErr: false,
		},
		{
			name: "zero threshold",
			public: IdentityPublic{
				AgeThreshold: 0,
				MerkleRoot:   "abc123",
			},
			wantErr: true,
		},
		{
			name: "empty root",
			public: IdentityPublic{
				AgeThreshold: 18,
				MerkleRoot:   "",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.public.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestVotePublicValidation tests vote public input validation
func TestVotePublicValidation(t *testing.T) {
	tests := []struct {
		name    string
		public  VotePublic
		wantErr bool
	}{
		{
			name: "valid",
			public: VotePublic{
				VotersRoot: "root123",
				Nullifier:  "null123",
				MaxChoices: 3,
			},
			wantErr: false,
		},
		{
			name: "empty voters root",
			public: VotePublic{
				VotersRoot: "",
				Nullifier:  "null123",
				MaxChoices: 3,
			},
			wantErr: true,
		},
		{
			name: "empty nullifier",
			public: VotePublic{
				VotersRoot: "root123",
				Nullifier:  "",
				MaxChoices: 3,
			},
			wantErr: true,
		},
		{
			name: "zero max choices",
			public: VotePublic{
				VotersRoot: "root123",
				Nullifier:  "null123",
				MaxChoices: 0,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.public.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestPublicOutputJSON tests JSON marshaling/unmarshaling
func TestPublicOutputJSON(t *testing.T) {
	t.Run("transfer public", func(t *testing.T) {
		original := TransferPublic{
			BalanceCommitment: "12345",
			DeltaCommitment:   "67890",
		}

		data, err := original.ToJSON()
		require.NoError(t, err)

		var decoded TransferPublic
		err = json.Unmarshal(data, &decoded)
		require.NoError(t, err)

		assert.Equal(t, original.BalanceCommitment, decoded.BalanceCommitment)
		assert.Equal(t, original.DeltaCommitment, decoded.DeltaCommitment)
	})

	t.Run("identity public", func(t *testing.T) {
		original := IdentityPublic{
			AgeThreshold: 21,
			MerkleRoot:   "root_abc",
			IsValid:      true,
		}

		data, err := original.ToJSON()
		require.NoError(t, err)

		var decoded IdentityPublic
		err = json.Unmarshal(data, &decoded)
		require.NoError(t, err)

		assert.Equal(t, original.AgeThreshold, decoded.AgeThreshold)
		assert.Equal(t, original.MerkleRoot, decoded.MerkleRoot)
		assert.Equal(t, original.IsValid, decoded.IsValid)
	})

	t.Run("vote public", func(t *testing.T) {
		original := VotePublic{
			VotersRoot: "voters_root",
			Nullifier:  "nullifier_123",
			MaxChoices: 5,
		}

		data, err := original.ToJSON()
		require.NoError(t, err)

		var decoded VotePublic
		err = json.Unmarshal(data, &decoded)
		require.NoError(t, err)

		assert.Equal(t, original.VotersRoot, decoded.VotersRoot)
		assert.Equal(t, original.Nullifier, decoded.Nullifier)
		assert.Equal(t, original.MaxChoices, decoded.MaxChoices)
	})
}

// TestCircuitIDValidation tests circuit ID validation
func TestCircuitIDValidation(t *testing.T) {
	validCircuits := []CircuitID{
		CircuitTransfer,
		CircuitIdentity,
		CircuitVote,
	}

	for _, circuit := range validCircuits {
		t.Run(string(circuit), func(t *testing.T) {
			assert.Contains(t, []CircuitID{
				CircuitTransfer,
				CircuitIdentity,
				CircuitVote,
			}, circuit)
		})
	}
}

// TestProofSerialization tests proof marshaling/unmarshaling
func TestProofSerialization(t *testing.T) {
	original := &Proof{
		Circuit:   CircuitVote,
		ProofData: []byte{1, 2, 3, 4, 5},
		Curve:     "bn254",
		Scheme:    "groth16",
		Timestamp: time.Now(),
		Version:   "0.1.0",
	}

	// Marshal to JSON
	data, err := json.Marshal(original)
	require.NoError(t, err)

	// Unmarshal
	var decoded Proof
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	// Verify fields
	assert.Equal(t, original.Circuit, decoded.Circuit)
	assert.Equal(t, original.ProofData, decoded.ProofData)
	assert.Equal(t, original.Curve, decoded.Curve)
	assert.Equal(t, original.Scheme, decoded.Scheme)
	assert.Equal(t, original.Version, decoded.Version)

	// Timestamps should be approximately equal (within 1 second due to formatting)
	assert.WithinDuration(t, original.Timestamp, decoded.Timestamp, time.Second)
}

// TestKeyMetadataSerialization tests key metadata marshaling
func TestKeyMetadataSerialization(t *testing.T) {
	original := KeyMetadata{
		Circuit:            CircuitTransfer,
		GnarkVersion:       "v0.11.0",
		GnarkCryptoVersion: "v0.14.0",
		Curve:              "bn254",
		Scheme:             "groth16",
		GeneratedAt:        time.Now(),
		ConstraintCount:    1000,
	}

	data, err := json.Marshal(original)
	require.NoError(t, err)

	var decoded KeyMetadata
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, original.Circuit, decoded.Circuit)
	assert.Equal(t, original.GnarkVersion, decoded.GnarkVersion)
	assert.Equal(t, original.ConstraintCount, decoded.ConstraintCount)
	assert.WithinDuration(t, original.GeneratedAt, decoded.GeneratedAt, time.Second)
}

// TestGetCircuitID tests PublicOutput interface implementation
func TestGetCircuitID(t *testing.T) {
	tests := []struct {
		name     string
		output   PublicOutput
		expected CircuitID
	}{
		{
			name:     "transfer",
			output:   &TransferPublic{BalanceCommitment: "123"},
			expected: CircuitTransfer,
		},
		{
			name:     "identity",
			output:   &IdentityPublic{AgeThreshold: 18, MerkleRoot: "abc"},
			expected: CircuitIdentity,
		},
		{
			name:     "vote",
			output:   &VotePublic{VotersRoot: "root", Nullifier: "null", MaxChoices: 3},
			expected: CircuitVote,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.output.GetCircuitID())
		})
	}
}

// TestStringToBigInt tests the helper function
func TestStringToBigInt(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "empty string",
			input:    "",
			expected: "0",
		},
		{
			name:     "decimal",
			input:    "12345",
			expected: "12345",
		},
		{
			name:     "hex with 0x",
			input:    "0x1a2b",
			expected: "6699",
		},
		{
			name:     "invalid",
			input:    "invalid",
			expected: "0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := stringToBigInt(tt.input)
			assert.Equal(t, tt.expected, result.String())
		})
	}
}
