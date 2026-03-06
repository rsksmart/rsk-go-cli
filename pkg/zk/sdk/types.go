package sdk

// CircuitType represents different ZK circuit types
type CircuitType string

const (
	IdentityCircuit CircuitType = "identity"
	TransferCircuit CircuitType = "transfer"
	VotingCircuit   CircuitType = "vote"
)

// IsValidCircuitType checks if the circuit type is valid
func IsValidCircuitType(ct string) bool {
	switch CircuitType(ct) {
	case IdentityCircuit, TransferCircuit, VotingCircuit:
		return true
	default:
		return false
	}
}