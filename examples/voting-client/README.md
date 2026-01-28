## Private Voting Client Demo

This example demonstrates a complete private voting flow using Zero-Knowledge proofs on Rootstock.

### Features

- **Privacy**: Voter identity and choice remain private
- **Eligibility**: Proves voter is in the eligible set via Merkle proof
- **No Double Voting**: Nullifiers prevent voting twice
- **On-Chain Verification**: Votes recorded immutably on Rootstock

### Architecture

```
┌─────────────┐
│   Voter     │
│  (off-chain)│
└──────┬──────┘
       │ 1. Generate ZK Proof
       │    (voter secret, choice, Merkle path)
       │
       ▼
┌─────────────────┐
│  ZK SDK         │
│  - Circuit: vote│
│  - Prove        │
│  - Verify       │
└──────┬──────────┘
       │ 2. Proof + Public Data
       │    (nullifier, voters root)
       │
       ▼
┌────────────────────┐
│  Rootstock         │
│  VotingWithZK.sol  │
│  - Check nullifier │
│  - Record vote     │
└────────────────────┘
```

### Prerequisites

1. **ZK Keys Generated**:
   ```bash
   # From project root
   ./rsk-zk-cli zk setup --circuit vote --out zk/keys/vote
   ```

2. **Contract Deployed** (optional for demo):
   ```bash
   cd ../../contracts
   npm install
   npx hardhat compile
   npx hardhat run scripts/deploy.js --network rskRegtest
   ```

3. **Environment Setup**:
   ```bash
   export RSK_RPC="http://localhost:4444"
   export CONTRACT_ADDR="0x..."  # From deployment
   export PRIVATE_KEY="your_private_key"
   export VOTER_SECRET="12345678901234567890"
   export VOTERS_ROOT="..."  # Merkle root of eligible voters
   ```

### Running the Demo

#### Mode 1: Local Proof Generation (No Blockchain)

```bash
# From project root
go run examples/voting-client/main.go
```

This will:
1. Generate a ZK proof for your vote
2. Verify the proof locally
3. Show simulated tallies (no real transaction)

#### Mode 2: Full Flow with Rootstock

```bash
# Ensure environment variables are set
export CONTRACT_ADDR="0x..."
export PRIVATE_KEY="..."

# Run the client
go run examples/voting-client/main.go
```

This will:
1. Generate ZK proof
2. Verify locally
3. Submit transaction to Rootstock
4. Query on-chain tallies

### Configuration

Edit `main.go` or use environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `KEYS_DIR` | Path to ZK keys | `zk/keys` |
| `VOTER_SECRET` | Your voter secret | (demo value) |
| `VOTERS_ROOT` | Merkle root of eligible voters | (demo value) |
| `RSK_RPC` | Rootstock RPC URL | `http://localhost:4444` |
| `CONTRACT_ADDR` | Voting contract address | (required for on-chain) |
| `PRIVATE_KEY` | Your private key | (required for on-chain) |

### Understanding the Flow

#### 1. Voter Preparation

```go
// Voter has:
// - voter_secret (private, unique identifier)
// - choice (0, 1, or 2 for a 3-option vote)
// - Merkle path (proof of eligibility)

input := sdk.VoteInput{
    VoterSecret:   "12345...",
    Choice:        1,
    MerklePath:    [...],  // From voter registry
    MerkleIndices: [...],
}
```

#### 2. Proof Generation

```go
// Generate ZK proof that proves:
// - Voter is eligible (Merkle proof)
// - Choice is valid
// - Nullifier is correct

proof, public, err := zkService.GenerateVoteProof(ctx, input, public)
```

The proof reveals:
- ✅ Nullifier (unique, prevents double voting)
- ✅ Voters root (public registry reference)
- ❌ Voter identity (hidden)
- ❌ Vote choice (can be hidden or revealed)

#### 3. Contract Submission

```solidity
// Contract receives:
function submitVote(
    bytes32 nullifier,    // Unique ID (not linked to voter)
    uint256 choice,       // Vote choice
    bytes calldata proof  // ZK proof
)
```

Contract verifies:
- Nullifier not used before
- (Optionally) Proof is valid
- Records vote

#### 4. Tally Querying

```go
// Anyone can query public tallies
tallies, err := contract.GetAllTallies()
// Returns: [5, 12, 8] (for 3 choices)
```

### Security Notes

⚠️ **Demo Limitations**:
- Uses basic trusted setup (not production-ready)
- Simplified Merkle tree construction
- Off-chain proof verification for simplicity

✅ **Production Requirements**:
1. **Trusted Setup**: Use MPC ceremony for key generation
2. **On-Chain Verification**: Deploy Groth16 verifier contract
3. **Merkle Registry**: Implement proper voter registration
4. **Time Windows**: Add voting period constraints
5. **Access Control**: Role-based contract management

### Troubleshooting

**Error: `key files not found`**
```bash
# Generate keys first
./rsk-zk-cli zk setup --circuit vote
```

**Error: `failed to connect to Rootstock`**
```bash
# Check RPC URL and ensure node is running
curl -X POST -H "Content-Type: application/json" \
  --data '{"jsonrpc":"2.0","method":"eth_blockNumber","params":[],"id":1}' \
  $RSK_RPC
```

**Error: `invalid Merkle path`**
- Ensure your `MerklePath` and `MerkleIndices` are correctly computed
- Path length must match `MerkleDepth` in the circuit (10)
- See `docs/merkle-trees.md` for construction details

### Next Steps

1. **Customize**: Modify the circuit for your voting needs
2. **Integration**: Add voter registration system
3. **UI**: Build a web interface for voters
4. **Audit**: Get circuit and contract audited
5. **Deploy**: Launch on Rootstock Testnet/Mainnet

### Resources

- [gnark Documentation](https://docs.gnark.consensys.io/)
- [Rootstock Docs](https://dev.rootstock.io/)
- [ZK-SNARK Primer](https://z.cash/technology/zksnarks/)
- [Groth16 Paper](https://eprint.iacr.org/2016/260)

---

**Questions?** Open an issue or discussion on GitHub.
