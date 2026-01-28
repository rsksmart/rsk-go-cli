#!/bin/bash
set -e

echo "========================================="
echo "Rootstock ZK SDK - Setup Script"
echo "========================================="
echo ""

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if Go is installed
echo "Checking prerequisites..."
if ! command -v go &> /dev/null; then
    echo -e "${RED}Error: Go is not installed${NC}"
    echo "Please install Go 1.22+ from https://go.dev/dl/"
    exit 1
fi

GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
echo -e "${GREEN}✓${NC} Go $GO_VERSION installed"

# Check Go version (require 1.22+)
REQUIRED_GO_VERSION="1.22"
if ! go version | grep -q "go$REQUIRED_GO_VERSION" && ! go version | grep -q "go1.2[3-9]" && ! go version | grep -q "go1.[3-9]"; then
    echo -e "${YELLOW}Warning: Go 1.22+ recommended (you have $GO_VERSION)${NC}"
fi

# Download dependencies
echo ""
echo "Downloading Go dependencies..."
go mod download
go mod tidy
echo -e "${GREEN}✓${NC} Dependencies downloaded"

# Build CLI
echo ""
echo "Building rsk-zk-cli..."
go build -o rsk-zk-cli ./cmd/cli
echo -e "${GREEN}✓${NC} CLI built successfully"

# Test the CLI
echo ""
echo "Testing CLI..."
./rsk-zk-cli version
echo -e "${GREEN}✓${NC} CLI is working"

# Ask about key generation
echo ""
echo "========================================="
echo "ZK Key Generation"
echo "========================================="
echo ""
echo "ZK proving/verifying keys need to be generated for each circuit."
echo -e "${YELLOW}Warning: This process can take 5-15 minutes total.${NC}"
echo ""
read -p "Generate keys now? (y/n) " -n 1 -r
echo

if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo ""
    echo "Generating keys for all circuits..."
    echo ""
    
    mkdir -p zk/keys
    
    # Vote circuit (most common)
    echo "1/3: Generating keys for vote circuit..."
    ./rsk-zk-cli zk setup --circuit vote --out zk/keys/vote
    echo -e "${GREEN}✓${NC} Vote circuit keys generated"
    echo ""
    
    # Transfer circuit
    echo "2/3: Generating keys for transfer circuit..."
    ./rsk-zk-cli zk setup --circuit transfer --out zk/keys/transfer
    echo -e "${GREEN}✓${NC} Transfer circuit keys generated"
    echo ""
    
    # Identity circuit
    echo "3/3: Generating keys for identity circuit..."
    ./rsk-zk-cli zk setup --circuit identity --out zk/keys/identity
    echo -e "${GREEN}✓${NC} Identity circuit keys generated"
    echo ""
    
    echo -e "${GREEN}✓${NC} All keys generated successfully"
else
    echo ""
    echo "Skipping key generation."
    echo "You can generate them later with:"
    echo "  make setup-keys"
    echo "or individually:"
    echo "  ./rsk-zk-cli zk setup --circuit vote"
fi

# Check if Node.js is installed (for contracts)
echo ""
echo "========================================="
echo "Smart Contract Setup (Optional)"
echo "========================================="
echo ""

if command -v node &> /dev/null; then
    NODE_VERSION=$(node --version)
    echo -e "${GREEN}✓${NC} Node.js $NODE_VERSION installed"
    
    read -p "Install contract dependencies and compile? (y/n) " -n 1 -r
    echo
    
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        echo ""
        echo "Installing Hardhat dependencies..."
        cd contracts
        npm install
        echo -e "${GREEN}✓${NC} Dependencies installed"
        
        echo ""
        echo "Compiling contracts..."
        npx hardhat compile
        echo -e "${GREEN}✓${NC} Contracts compiled"
        cd ..
    fi
else
    echo -e "${YELLOW}Node.js not found (optional for contracts)${NC}"
    echo "Install from https://nodejs.org if you want to deploy contracts"
fi

# Run tests
echo ""
echo "========================================="
echo "Running Tests"
echo "========================================="
echo ""

read -p "Run test suite? (y/n) " -n 1 -r
echo

if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo ""
    echo "Running tests..."
    go test ./... -v
    echo -e "${GREEN}✓${NC} Tests completed"
fi

# Final summary
echo ""
echo "========================================="
echo "✅ Setup Complete!"
echo "========================================="
echo ""
echo "You can now:"
echo ""
echo "  1. Generate a proof:"
echo "     ./rsk-zk-cli zk generate --circuit vote \\"
echo "       --witness examples/inputs/vote-witness.json \\"
echo "       --public examples/inputs/vote-public.json \\"
echo "       --out proof.json"
echo ""
echo "  2. Verify a proof:"
echo "     ./rsk-zk-cli zk verify --circuit vote \\"
echo "       --proof proof.json \\"
echo "       --public proof.json.public.json"
echo ""
echo "  3. Run the demo:"
echo "     make demo-voting"
echo ""
echo "  4. Read the docs:"
echo "     - README.md"
echo "     - docs/QUICKSTART.md"
echo ""
echo "For help: ./rsk-zk-cli --help"
echo ""
echo "Happy building! 🚀"
echo ""
