# 🔐 Rootstock ZK-SNARK SDK

<div align="center">

[![Go Version](https://img.shields.io/badge/go-1.22+-00ADD8?style=for-the-badge&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/license-MIT-green?style=for-the-badge)](LICENSE)
[![gnark](https://img.shields.io/badge/gnark-v0.11.0-FF6B6B?style=for-the-badge)](https://github.com/ConsenSys/gnark)
[![Rootstock](https://img.shields.io/badge/Rootstock-powered-FFA500?style=for-the-badge)](https://rootstock.io)

**Production-grade Zero-Knowledge proofs for privacy-preserving DeFi and identity dApps on Rootstock**

[Features](#-features) • [Quick Start](#-quick-start) • [Documentation](#-documentation) • [Examples](#-examples)

</div>

---

## 🌟 What Is This Project?

**Rootstock ZK-SNARK SDK** is a complete, production-ready Go SDK that brings **Zero-Knowledge proofs** to the Rootstock blockchain. It enables developers to build **privacy-preserving applications** where users can prove statements about their data **without revealing the data itself**.

### 🎯 The Problem It Solves

Traditional blockchain transactions are **transparent**—everyone can see amounts, addresses, and transaction details. This creates privacy concerns for:
- **DeFi**: Users don't want to expose their balances or trading strategies
- **Identity**: Users need to prove eligibility (e.g., age ≥ 18) without revealing their exact age
- **Voting**: Citizens want to vote anonymously while proving they're eligible

### ✨ The Solution

This SDK provides **ZK-SNARK circuits** that let you:
- ✅ **Prove** you have enough balance for a transfer **without revealing the amount**
- ✅ **Prove** you're over 18 **without revealing your exact age**
- ✅ **Vote anonymously** while proving you're an eligible voter

**All verified cryptographically, trustlessly, on-chain.**

---

## 🏗️ Project Architecture & Flow

```
┌─────────────────────────────────────────────────────────────────┐
│                    ZK-SNARK PROOF LIFECYCLE                      │
└─────────────────────────────────────────────────────────────────┘

1. SETUP (One-time, per circuit)
   ┌──────────────┐
   │ Circuit Code │ ──► Compile ──► Generate Keys ──► Save Keys
   └──────────────┘      (gnark)      (Groth16)        (zk/keys/)

2. PROOF GENERATION (Every transaction)
   ┌──────────────┐     ┌──────────────┐     ┌──────────────┐
   │ Private Data │ ──► │ ZK Circuit   │ ──► │ ZK Proof     │
   │ (Witness)    │     │ (Constraints)│     │ (200-300B)   │
   └──────────────┘     └──────────────┘     └──────────────┘
         │                      │                      │
         └──────────────────────┴──────────────────────┘
                                │
                                ▼
                         ┌──────────────┐
                         │ Public Inputs│
                         │ (Commitment) │
                         └──────────────┘

3. VERIFICATION (On-chain or Off-chain)
   ┌──────────────┐     ┌──────────────┐     ┌──────────────┐
   │ ZK Proof     │ ──► │ Verifying Key│ ──► │ ✓ Valid      │
   │ Public Inputs│     │ (Groth16)    │     │ ✗ Invalid    │
   └──────────────┘     └──────────────┘     └──────────────┘

4. ON-CHAIN SUBMISSION (Rootstock)
   ┌──────────────┐     ┌──────────────┐     ┌──────────────┐
   │ Proof + Data │ ──► │ Smart        │ ──► │ Contract     │
   │              │     │ Contract     │     │ State Update │
   └──────────────┘     └──────────────┘     └──────────────┘
```

### 📦 Project Structure

```
rsk-zk-sdk/
├── cmd/
│   ├── cli/                    # 🎯 Main CLI entry point
│   └── setup-demo-data/         # 🧪 Demo data generator
├── pkg/
│   ├── sdk/                    # 💎 Core SDK (proof generation/verification)
│   ├── circuits/               # ⚡ ZK circuit definitions
│   │   ├── transfer/           #   Confidential transfers
│   │   ├── identity/           #   Age verification
│   │   └── voting/             #   Private voting
│   ├── cli/                    # 🖥️  CLI command implementations
│   ├── bridge/                 # 🌉 Rootstock blockchain integration
│   └── utils/                  # 🔧 Merkle trees, hashing utilities
├── contracts/
│   └── contracts/
│       └── VotingWithZK.sol    # 📝 Solidity voting contract
├── examples/
│   ├── inputs/                 # 📄 Sample JSON inputs
│   └── voting-client/           # 🎮 Demo voting application
└── zk/keys/                     # 🔑 Pre-generated circuit keys (demo)
```

---

## ✨ Features

### 🎯 Core Capabilities

| Feature | Description | Status |
|---------|-------------|--------|
| **Three ZK Circuits** | Transfer, Identity, Voting | ✅ Production |
| **Groth16 Proofs** | Industry-standard ZK-SNARK | ✅ BN254 curve |
| **MiMC Hashing** | Circuit-compatible cryptography | ✅ Implemented |
| **Merkle Trees** | Membership proofs for eligibility | ✅ Production-grade |
| **CLI Tool** | Complete command-line interface | ✅ Cobra-based |
| **RPC Bridge** | Rootstock blockchain integration | ✅ JSON-RPC |
| **Solidity Contracts** | On-chain verification ready | ✅ Hardhat setup |
| **25+ Unit Tests** | Comprehensive test coverage | ✅ All passing |

### 🔬 Technical Specifications

- **Proof System**: Groth16 (Groth16-SNARK)
- **Curve**: BN254 (Barreto-Naehrig 254-bit)
- **Hash Function**: MiMC (Miyaguchi-Preneel)
- **Constraints**: 500-8,500 per circuit
- **Proof Size**: ~200-300 bytes (extremely compact!)
- **Verification Time**: <1ms (lightning fast)

---

## 🚀 Quick Start

### Prerequisites

- **Go 1.22+** ([Download](https://go.dev/dl/))
- **Git** (for cloning)
- **Node.js 18+** (optional, for Solidity contracts)

### Installation

```bash
# Clone the repository
git clone https://github.com/rsksmart/rsk-zk-sdk
cd rsk-zk-sdk

# Install Go dependencies
go mod tidy

# Build the CLI
go build -o rsk-zk-cli.exe ./cmd/cli

# Build demo data generator
go build -o setup-demo-data.exe ./cmd/setup-demo-data

# Verify installation
./rsk-zk-cli.exe version
```

### 🎬 Generate Your First ZK Proof (5 Minutes)

```bash
# Step 1: Generate valid demo data (circuit-compatible inputs)
./setup-demo-data.exe

# Step 2: Generate circuit keys (trusted setup - takes ~1-2 seconds)
./rsk-zk-cli.exe zk setup --circuit vote --out zk/keys/vote

# Step 3: Generate a ZK proof
./rsk-zk-cli.exe zk generate \
  --circuit vote \
  --witness examples/inputs/vote-witness.json \
  --public examples/inputs/vote-public.json \
  --out proof.json

# Step 4: Verify the proof
./rsk-zk-cli.exe zk verify \
  --circuit vote \
  --proof proof.json \
  --public proof.json.public.json

# ✅ Success! Proof verified cryptographically
```

---

## 📖 Complete Usage Guide

### 🛠️ CLI Commands

#### 1. **Setup Circuit Keys** (Trusted Setup)

Generate proving and verifying keys for a circuit. **Required once per circuit.**

```bash
# Generate keys for voting circuit
./rsk-zk-cli.exe zk setup --circuit vote --out zk/keys/vote

# Generate keys for transfer circuit
./rsk-zk-cli.exe zk setup --circuit transfer --out zk/keys/transfer

# Generate keys for identity circuit
./rsk-zk-cli.exe zk setup --circuit identity --out zk/keys/identity
```

**Output:**
```
✓ Trusted setup complete!
  Circuit: vote
  Constraints: 8485
  Keys directory: zk/keys/vote
  Total time: 1.5s
```

**⏱️ Performance:**
- Transfer: ~0.1s (661 constraints)
- Identity: ~1.2s (8,814 constraints)
- Voting: ~1.5s (8,485 constraints)

#### 2. **Generate ZK Proof**

Create a zero-knowledge proof from private inputs.

```bash
./rsk-zk-cli.exe zk generate \
  --circuit <circuit-name> \
  --witness <witness-file.json> \
  --public <public-inputs.json> \
  --out <output-proof.json>
```

**Example - Voting:**
```bash
./rsk-zk-cli.exe zk generate \
  --circuit vote \
  --witness examples/inputs/vote-witness.json \
  --public examples/inputs/vote-public.json \
  --out my-vote-proof.json
```

**Example - Transfer:**
```bash
./rsk-zk-cli.exe zk generate \
  --circuit transfer \
  --witness examples/inputs/transfer-witness.json \
  --public examples/inputs/transfer-public.json \
  --out transfer-proof.json
```

**Output:**
```
Generating private voting proof...
✓ Proof generated successfully
  Circuit: vote
  Proof: my-vote-proof.json
  Public output: my-vote-proof.json.public.json
```

#### 3. **Verify ZK Proof**

Verify a proof's validity without knowing private inputs.

```bash
./rsk-zk-cli.exe zk verify \
  --circuit <circuit-name> \
  --proof <proof-file.json> \
  --public <public-inputs.json>
```

**Example:**
```bash
./rsk-zk-cli.exe zk verify \
  --circuit vote \
  --proof my-vote-proof.json \
  --public my-vote-proof.json.public.json
```

**Output:**
```
Verifying vote proof...
✓ Proof verified successfully
  Circuit: vote
  Scheme: groth16
  Curve: bn254
  Generated: 2026-01-14 16:12:18
```

#### 4. **Bridge to Rootstock**

Prepare a proof for on-chain submission (with guidance).

```bash
./rsk-zk-cli.exe zk bridge vote \
  --proof <proof-file.json> \
  --public <public-inputs.json> \
  --contract <contract-address> \
  --rpc <rpc-url> \
  --private-key <your-private-key>
```

**Example:**
```bash
./rsk-zk-cli.exe zk bridge vote \
  --proof my-vote-proof.json \
  --public my-vote-proof.json.public.json \
  --contract 0x1234567890123456789012345678901234567890 \
  --rpc http://localhost:4444 \
  --private-key 0xYOUR_PRIVATE_KEY
```

**Output:**
```
✓ Proof verified locally
Proof is ready to be bridged to Rootstock.
Use your preferred Rootstock/Ethereum client or SDK to submit...
```

---

## 🧪 Testing Guide

### Run All Tests

```bash
# Run all unit tests
go test ./pkg/... -v

# Expected: 25+ tests, all PASS
```

**Test Coverage:**
- ✅ `pkg/bridge`: 3 tests
- ✅ `pkg/circuits/identity`: 3 tests
- ✅ `pkg/circuits/transfer`: 3 tests
- ✅ `pkg/circuits/voting`: 3 tests
- ✅ `pkg/sdk`: 13 tests
- ✅ `pkg/utils`: 3 tests

### Complete Test Workflow

```powershell
# 1. Build everything
go mod tidy
go build -o rsk-zk-cli.exe ./cmd/cli
go build -o setup-demo-data.exe ./cmd/setup-demo-data

# 2. Run unit tests
go test ./pkg/... -v

# 3. Generate demo data
./setup-demo-data.exe

# 4. Test voting circuit end-to-end
./rsk-zk-cli.exe zk setup --circuit vote --out zk/keys/vote
mkdir examples\outputs -ErrorAction SilentlyContinue
./rsk-zk-cli.exe zk generate --circuit vote --witness examples/inputs/vote-witness.json --public examples/inputs/vote-public.json --out examples/outputs/vote-proof.json
./rsk-zk-cli.exe zk verify --circuit vote --proof examples/outputs/vote-proof.json --public examples/outputs/vote-proof.json.public.json

# 5. Test transfer circuit
./rsk-zk-cli.exe zk setup --circuit transfer --out zk/keys/transfer
./rsk-zk-cli.exe zk generate --circuit transfer --witness examples/inputs/transfer-witness.json --public examples/inputs/transfer-public.json --out examples/outputs/transfer-proof.json
./rsk-zk-cli.exe zk verify --circuit transfer --proof examples/outputs/transfer-proof.json --public examples/outputs/transfer-proof.json.public.json

# 6. Test Solidity contracts (optional)
cd contracts
npm install
npx hardhat compile
cd ..
```

### Performance Benchmarks

| Circuit   | Constraints | Setup Time | Proof Time | Verify Time |
|-----------|-------------|------------|------------|-------------|
| **Vote**      | 8,485       | ~1.5s      | ~0.15s     | ~1ms        |
| **Transfer**  | 661        | ~0.1s      | ~0.04s     | ~1ms        |
| **Identity**  | 8,814      | ~1.2s      | ~0.14s     | ~1ms        |

*Tested on: Windows 11, Intel i7, 16GB RAM*

---

## 💻 SDK Usage (Go Code)

### Basic Example

```go
package main

import (
    "context"
    "fmt"
    "github.com/rsksmart/rsk-zk-sdk/pkg/sdk"
)

func main() {
    // Initialize ZK service
    config := &sdk.Config{
        KeysDir: "zk/keys",
        Curve:   sdk.CurveBN254,
    }
    
    zkService, err := sdk.NewZKService(config)
    if err != nil {
        panic(err)
    }
    
    ctx := context.Background()
    
    // Prepare voting inputs
    witness := sdk.VoteInput{
        VoterSecret:   "my_secret_123",
        Choice:        1,
        MerklePath:    []string{ /* Merkle proof path */ },
        MerkleIndices: []uint64{ /* Path indices */ },
    }
    
    public := sdk.VotePublic{
        VotersRoot: "merkle_root_hash",
        Nullifier:  "nullifier_hash",
        MaxChoices: 3,
    }
    
    // Generate proof
    proof, publicOut, err := zkService.GenerateVoteProof(ctx, witness, public)
    if err != nil {
        panic(err)
    }
    
    fmt.Printf("Proof generated: %s\n", proof.ProofData)
    
    // Verify proof
    err = zkService.VerifyVoteProof(ctx, proof, *publicOut)
    if err != nil {
        panic(err)
    }
    
    fmt.Println("✓ Proof verified successfully!")
}
```

### Available SDK Methods

```go
// Transfer Circuit
proof, public, err := zkService.GenerateTransferProof(ctx, witness, public)
err := zkService.VerifyTransferProof(ctx, proof, public)

// Identity Circuit
proof, public, err := zkService.GenerateIdentityProof(ctx, witness, public)
err := zkService.VerifyIdentityProof(ctx, proof, public)

// Voting Circuit
proof, public, err := zkService.GenerateVoteProof(ctx, witness, public)
err := zkService.VerifyVoteProof(ctx, proof, public)
```

---

## ⚡ ZK Circuits Explained

### 1. 🔒 Confidential Transfer Circuit

**Purpose**: Prove a balance update is correct without revealing the transfer amount.

**Private Inputs:**
- `balance_before`: Starting balance
- `delta`: Transfer amount (can be negative)
- `blinding_factor`: Random secret for commitment

**Public Outputs:**
- `balance_commitment`: Hash commitment to new balance

**Constraint:**
```
balance_after = balance_before + delta
commitment = MiMC(balance_after, blinding_factor)
```

**Use Case**: Hide transaction amounts in DeFi while proving correctness.

**Constraints**: ~661 | **Proof Time**: ~0.04s

---

### 2. 🆔 Identity Verification Circuit

**Purpose**: Prove age is above a threshold without revealing exact age.

**Private Inputs:**
- `age`: Actual age (hidden)
- `secret`: Random secret
- `merkle_path`: Merkle proof path
- `merkle_indices`: Path direction indicators

**Public Inputs:**
- `age_threshold`: Minimum required age (e.g., 18)
- `merkle_root`: Root of eligible users tree

**Constraints:**
```
age ≥ age_threshold
leaf = MiMC(age, secret)
merkle_proof_valid(leaf, merkle_path, merkle_root)
```

**Use Case**: Age-restricted services, KYC without revealing personal data.

**Constraints**: ~8,814 | **Proof Time**: ~0.14s

---

### 3. 🗳️ Private Voting Circuit

**Purpose**: Vote anonymously while proving eligibility and preventing double-voting.

**Private Inputs:**
- `voter_secret`: Voter's secret identifier
- `choice`: Vote choice (0, 1, 2, ...)
- `merkle_path`: Merkle proof of voter eligibility
- `merkle_indices`: Path direction indicators

**Public Outputs:**
- `voters_root`: Root of eligible voters Merkle tree
- `nullifier`: Hash(voter_secret) - prevents double voting
- `max_choices`: Maximum number of choices

**Constraints:**
```
0 ≤ choice < max_choices
nullifier = MiMC(voter_secret)
leaf = nullifier
merkle_proof_valid(leaf, merkle_path, voters_root)
```

**Use Case**: Anonymous voting systems, DAO governance, polls.

**Constraints**: ~8,485 | **Proof Time**: ~0.15s

---

## 📝 Input File Formats

### Voting Witness (`vote-witness.json`)

```json
{
  "voter_secret": "7742336624903069810900664063117768706523412964215632633796571888769811740241",
  "choice": 1,
  "merkle_path": [
    "51823111150577857515985985896645311469406596440705898438500149356648569371248",
    "...",
    "0"
  ],
  "merkle_indices": [0, 1, 0, 1, 0, 1, 0, 1, 0, 1]
}
```

### Voting Public Inputs (`vote-public.json`)

```json
{
  "voters_root": "9905578857903241519274419860520291211239608900840332589465758962310794600905",
  "nullifier": "18906369525402281494533809868646536783861407495429070015140194040195237258543",
  "max_choices": 3
}
```

### Transfer Witness (`transfer-witness.json`)

```json
{
  "balance_before": 1000,
  "delta": 250,
  "blinding_factor": "1299345085979982583820244517505038255698306360665106428977182088842275233876"
}
```

### Transfer Public Inputs (`transfer-public.json`)

```json
{
  "balance_commitment": "7990567825153442620669013194483949926038800849067378269743135712882281736930"
}
```

---

## 🎮 Examples

### Demo: Private Voting System

Run the complete voting demo:

```bash
# Generate demo data
./setup-demo-data.exe

# Generate keys
./rsk-zk-cli.exe zk setup --circuit vote --out zk/keys/vote

# Run the voting client demo
go run examples/voting-client/main.go
```

**What it demonstrates:**
- ✅ Generating a ZK proof for a vote
- ✅ Verifying the proof locally
- ✅ Simulating contract submission
- ✅ Querying vote tallies

### Solidity Contract Integration

```bash
# Compile contracts
cd contracts
npm install
npx hardhat compile

# Deploy to Rootstock Testnet
npx hardhat run scripts/deploy.js --network rskTestnet
```

---

## 🔧 Troubleshooting

### Issue: "constraint not satisfied" error

**Cause**: Input data doesn't satisfy circuit constraints.

**Solution**: 
```bash
# Regenerate valid demo data with MiMC-compatible hashing
./setup-demo-data.exe
```

### Issue: "keys not found"

**Cause**: Circuit keys haven't been generated.

**Solution**:
```bash
./rsk-zk-cli.exe zk setup --circuit <circuit-name> --out zk/keys/<circuit-name>
```

### Issue: "makeslice: len out of range"

**Cause**: Circuit was modified but keys weren't regenerated.

**Solution**:
```bash
# Delete old keys and regenerate
rm -r zk/keys/<circuit-name>
./rsk-zk-cli.exe zk setup --circuit <circuit-name> --out zk/keys/<circuit-name>
```

### Issue: Build errors

**Solution**:
```bash
# Clean and rebuild
go clean -modcache
go mod tidy
go build ./...
```

---

## 🔐 Security Considerations

### ✅ Implemented Security Features

- **Private inputs never logged or persisted**
- **Type-safe API prevents misuse**
- **Input validation at all layers**
- **Secure key management with metadata**
- **Clear separation of public/private data**

### ⚠️ Production Requirements

- **Trusted Setup**: Current keys use basic setup (demo only). Production requires **multi-party computation (MPC) ceremony**.
- **Circuit Auditing**: Custom circuits should be audited by ZK experts before mainnet use.
- **Key Management**: Store keys securely, never commit private keys to version control.

---

## 📊 Dependencies & Versions

| Package | Version | Purpose |
|---------|---------|---------|
| **Go** | 1.22+ | Language runtime |
| **gnark** | v0.11.0 | ZK-SNARK library |
| **gnark-crypto** | v0.14.0 | Cryptographic primitives |
| **Cobra** | v1.8.1 | CLI framework |
| **Solidity** | 0.8.24 | Smart contract language |
| **Hardhat** | 2.22.0 | Contract development |

---

## 🤝 Contributing

Contributions are welcome! Please:

1. Fork the repository
2. Create a feature branch
3. Add tests for new features
4. Ensure all tests pass: `go test ./...`
5. Submit a pull request

See [CONTRIBUTING.md](CONTRIBUTING.md) for detailed guidelines.

---

## 📄 License

**MIT License** - See [LICENSE](LICENSE) file for details.

---

## 🙏 Acknowledgments

- **[gnark](https://github.com/ConsenSys/gnark)** - High-performance ZK-SNARK library
- **[Rootstock](https://rootstock.io)** - Bitcoin-powered smart contract platform
- **Contributors** - Everyone who provided feedback and testing

---



<div align="center">



[⬆ Back to Top](#-rootstock-zk-snark-sdk)

</div>
