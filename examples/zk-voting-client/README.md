# ZK Voting Client Example

This example demonstrates how to use the rsk-go-cli ZK SDK to generate and verify zero-knowledge proofs for anonymous voting.

## Prerequisites

- Go 1.19+
- Circuit keys generated (see main CLI documentation)

## Usage

```bash
go run main.go
```

This will:
1. Load the voting circuit keys
2. Generate a ZK proof for a vote
3. Verify the proof

## Integration

This client can be integrated into voting applications to provide privacy-preserving vote casting and verification.