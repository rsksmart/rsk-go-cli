// Package sdk provides the core Zero-Knowledge proof SDK for Rootstock
package sdk

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/backend/groth16"
)

// CircuitID identifies supported ZK circuit types
type CircuitID string

const (
	// CircuitTransfer represents confidential transfer circuit
	CircuitTransfer CircuitID = "transfer"
	// CircuitIdentity represents age verification circuit
	CircuitIdentity CircuitID = "identity"
	// CircuitVote represents private voting circuit
	CircuitVote CircuitID = "vote"
)

// Proof represents a ZK-SNARK proof with metadata
type Proof struct {
	// Circuit identifies which circuit this proof is for
	Circuit CircuitID `json:"circuit"`
	
	// ProofData is the serialized proof bytes
	ProofData []byte `json:"proof_data"`
	
	// Curve specifies the elliptic curve used
	Curve string `json:"curve"`
	
	// Scheme identifies the proof system (e.g., "groth16")
	Scheme string `json:"scheme"`
	
	// Timestamp when the proof was generated
	Timestamp time.Time `json:"timestamp"`
	
	// Version of the SDK/circuit used
	Version string `json:"version"`
}

// MarshalJSON implements custom JSON marshaling for Proof
func (p *Proof) MarshalJSON() ([]byte, error) {
	type Alias Proof
	return json.Marshal(&struct {
		*Alias
		Timestamp string `json:"timestamp"`
	}{
		Alias:     (*Alias)(p),
		Timestamp: p.Timestamp.Format(time.RFC3339),
	})
}

// UnmarshalJSON implements custom JSON unmarshaling for Proof
func (p *Proof) UnmarshalJSON(data []byte) error {
	type Alias Proof
	aux := &struct {
		*Alias
		Timestamp string `json:"timestamp"`
	}{
		Alias: (*Alias)(p),
	}
	
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	
	var err error
	p.Timestamp, err = time.Parse(time.RFC3339, aux.Timestamp)
	return err
}

// PublicOutput represents the public outputs of a proof
type PublicOutput interface {
	// Validate checks if the public output is valid
	Validate() error
	
	// ToJSON converts to JSON representation
	ToJSON() ([]byte, error)
	
	// GetCircuitID returns the circuit this output belongs to
	GetCircuitID() CircuitID
}

// TransferInput contains private inputs for confidential transfer
type TransferInput struct {
	// BalanceBefore is the balance before the transfer
	BalanceBefore uint64 `json:"balance_before"`
	
	// Delta is the transfer amount (can be negative conceptually)
	Delta int64 `json:"delta"`
	
	// BlindingFactor for hiding the balance
	BlindingFactor string `json:"blinding_factor"`
}

// TransferPublic contains public outputs for confidential transfer
type TransferPublic struct {
	// BalanceCommitment is the commitment to the new balance
	BalanceCommitment string `json:"balance_commitment"`
	
	// DeltaCommitment is the commitment to the delta (optional)
	DeltaCommitment string `json:"delta_commitment,omitempty"`
}

// Validate implements PublicOutput interface
func (t *TransferPublic) Validate() error {
	if t.BalanceCommitment == "" {
		return fmt.Errorf("balance_commitment is required")
	}
	return nil
}

// ToJSON implements PublicOutput interface
func (t *TransferPublic) ToJSON() ([]byte, error) {
	return json.Marshal(t)
}

// GetCircuitID implements PublicOutput interface
func (t *TransferPublic) GetCircuitID() CircuitID {
	return CircuitTransfer
}

// IdentityInput contains private inputs for identity verification
type IdentityInput struct {
	// Age is the user's actual age
	Age uint64 `json:"age"`
	
	// Secret is used for commitment
	Secret string `json:"secret"`
	
	// MerklePath proves membership in the identity set
	MerklePath []string `json:"merkle_path"`
	
	// MerkleIndices for the path
	MerkleIndices []uint64 `json:"merkle_indices"`
}

// IdentityPublic contains public outputs for identity verification
type IdentityPublic struct {
	// AgeThreshold is the minimum age to prove
	AgeThreshold uint64 `json:"age_threshold"`
	
	// MerkleRoot of the identity set
	MerkleRoot string `json:"merkle_root"`
	
	// IsValid indicates if age >= threshold
	IsValid bool `json:"is_valid"`
}

// Validate implements PublicOutput interface
func (i *IdentityPublic) Validate() error {
	if i.MerkleRoot == "" {
		return fmt.Errorf("merkle_root is required")
	}
	if i.AgeThreshold == 0 {
		return fmt.Errorf("age_threshold must be positive")
	}
	return nil
}

// ToJSON implements PublicOutput interface
func (i *IdentityPublic) ToJSON() ([]byte, error) {
	return json.Marshal(i)
}

// GetCircuitID implements PublicOutput interface
func (i *IdentityPublic) GetCircuitID() CircuitID {
	return CircuitIdentity
}

// VoteInput contains private inputs for voting
type VoteInput struct {
	// VoterSecret uniquely identifies the voter
	VoterSecret string `json:"voter_secret"`
	
	// Choice is the vote selection (0-indexed)
	Choice uint64 `json:"choice"`
	
	// MerklePath proves voter eligibility
	MerklePath []string `json:"merkle_path"`
	
	// MerkleIndices for the path
	MerkleIndices []uint64 `json:"merkle_indices"`
}

// VotePublic contains public outputs for voting
type VotePublic struct {
	// VotersRoot is the Merkle root of eligible voters
	VotersRoot string `json:"voters_root"`
	
	// Nullifier prevents double voting (derived from VoterSecret)
	Nullifier string `json:"nullifier"`
	
	// ChoiceCommitment optionally hides the choice
	ChoiceCommitment string `json:"choice_commitment,omitempty"`
	
	// MaxChoices defines the valid choice range [0, MaxChoices)
	MaxChoices uint64 `json:"max_choices"`
}

// Validate implements PublicOutput interface
func (v *VotePublic) Validate() error {
	if v.VotersRoot == "" {
		return fmt.Errorf("voters_root is required")
	}
	if v.Nullifier == "" {
		return fmt.Errorf("nullifier is required")
	}
	if v.MaxChoices == 0 {
		return fmt.Errorf("max_choices must be positive")
	}
	return nil
}

// ToJSON implements PublicOutput interface
func (v *VotePublic) ToJSON() ([]byte, error) {
	return json.Marshal(v)
}

// GetCircuitID implements PublicOutput interface
func (v *VotePublic) GetCircuitID() CircuitID {
	return CircuitVote
}

// KeyPair holds proving and verifying keys for a circuit
type KeyPair struct {
	// ProvingKey for proof generation
	ProvingKey groth16.ProvingKey
	
	// VerifyingKey for proof verification
	VerifyingKey groth16.VerifyingKey
	
	// Metadata about the keys
	Meta KeyMetadata
}

// KeyMetadata stores information about circuit keys
type KeyMetadata struct {
	// Circuit identifier
	Circuit CircuitID `json:"circuit"`
	
	// GnarkVersion used to generate keys
	GnarkVersion string `json:"gnark_version"`
	
	// GnarkCryptoVersion used
	GnarkCryptoVersion string `json:"gnark_crypto_version"`
	
	// Curve used (e.g., "bn254")
	Curve string `json:"curve"`
	
	// Scheme used (e.g., "groth16")
	Scheme string `json:"scheme"`
	
	// GeneratedAt timestamp
	GeneratedAt time.Time `json:"generated_at"`
	
	// ConstraintCount in the circuit
	ConstraintCount int `json:"constraint_count"`
}

// MarshalJSON implements custom JSON marshaling for KeyMetadata
func (km *KeyMetadata) MarshalJSON() ([]byte, error) {
	type Alias KeyMetadata
	return json.Marshal(&struct {
		*Alias
		GeneratedAt string `json:"generated_at"`
	}{
		Alias:       (*Alias)(km),
		GeneratedAt: km.GeneratedAt.Format(time.RFC3339),
	})
}

// UnmarshalJSON implements custom JSON unmarshaling for KeyMetadata
func (km *KeyMetadata) UnmarshalJSON(data []byte) error {
	type Alias KeyMetadata
	aux := &struct {
		*Alias
		GeneratedAt string `json:"generated_at"`
	}{
		Alias: (*Alias)(km),
	}
	
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	
	var err error
	km.GeneratedAt, err = time.Parse(time.RFC3339, aux.GeneratedAt)
	return err
}

// Config holds SDK configuration
type Config struct {
	// KeysDir is the directory containing circuit keys
	KeysDir string
	
	// Curve specifies the elliptic curve to use
	Curve ecc.ID
	
	// LogLevel for debugging (0=off, 1=info, 2=debug)
	LogLevel int
	
	// CacheKeys determines if keys should be cached in memory
	CacheKeys bool
}

// DefaultConfig returns a configuration with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		KeysDir:   "zk/keys",
		Curve:     ecc.BN254,
		LogLevel:  1,
		CacheKeys: true,
	}
}

// Error types
var (
	// ErrCircuitNotSupported indicates an unsupported circuit ID
	ErrCircuitNotSupported = fmt.Errorf("circuit not supported")
	
	// ErrKeyNotFound indicates missing proving/verifying keys
	ErrKeyNotFound = fmt.Errorf("key files not found")
	
	// ErrInvalidProof indicates proof verification failed
	ErrInvalidProof = fmt.Errorf("proof verification failed")
	
	// ErrInvalidInput indicates invalid input data
	ErrInvalidInput = fmt.Errorf("invalid input data")
	
	// ErrKeyVersionMismatch indicates key version incompatibility
	ErrKeyVersionMismatch = fmt.Errorf("key version mismatch")
)
