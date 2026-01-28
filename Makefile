.PHONY: help build test clean install setup-keys lint fmt

# Default target
help:
	@echo "Rootstock ZK SDK - Makefile"
	@echo ""
	@echo "Available targets:"
	@echo "  build        - Build the CLI binary"
	@echo "  test         - Run all tests"
	@echo "  test-unit    - Run unit tests only"
	@echo "  test-circuits - Run circuit tests"
	@echo "  clean        - Remove build artifacts"
	@echo "  install      - Install the CLI to GOPATH/bin"
	@echo "  setup-keys   - Generate ZK keys for all circuits"
	@echo "  lint         - Run linters"
	@echo "  fmt          - Format Go code"
	@echo "  deps         - Download Go dependencies"
	@echo "  contracts    - Compile Solidity contracts"
	@echo ""

# Build the CLI binary
build:
	@echo "Building rsk-zk-cli..."
	go build -o rsk-zk-cli ./cmd/cli
	@echo "✓ Build complete: ./rsk-zk-cli"

# Run all tests
test:
	@echo "Running all tests..."
	go test -v ./...

# Run unit tests only
test-unit:
	@echo "Running unit tests..."
	go test -v ./pkg/sdk/... ./pkg/circuits/...

# Run circuit-specific tests
test-circuits:
	@echo "Running circuit tests..."
	go test -v ./pkg/circuits/...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "✓ Coverage report: coverage.html"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -f rsk-zk-cli
	rm -f coverage.out coverage.html
	rm -f examples/**/*.proof.json
	rm -f examples/**/proof.json
	rm -rf bin/ build/
	@echo "✓ Clean complete"

# Install CLI to GOPATH/bin
install: build
	@echo "Installing rsk-zk-cli..."
	go install ./cmd/cli
	@echo "✓ Installed to $(shell go env GOPATH)/bin/rsk-zk-cli"

# Generate ZK keys for all circuits (WARNING: Takes time!)
setup-keys:
	@echo "⚠️  Generating ZK keys for all circuits..."
	@echo "This may take several minutes..."
	@mkdir -p zk/keys
	./rsk-zk-cli zk setup --circuit transfer --out zk/keys/transfer
	./rsk-zk-cli zk setup --circuit identity --out zk/keys/identity
	./rsk-zk-cli zk setup --circuit vote --out zk/keys/vote
	@echo "✓ All keys generated"

# Quick key setup (for testing - single circuit)
setup-keys-quick:
	@echo "Generating keys for vote circuit only..."
	@mkdir -p zk/keys
	./rsk-zk-cli zk setup --circuit vote --out zk/keys/vote
	@echo "✓ Vote circuit keys generated"

# Run linters
lint:
	@echo "Running linters..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not installed, running go vet instead"; \
		go vet ./...; \
	fi

# Format Go code
fmt:
	@echo "Formatting code..."
	go fmt ./...
	@echo "✓ Formatting complete"

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy
	@echo "✓ Dependencies updated"

# Compile Solidity contracts
contracts:
	@echo "Compiling Solidity contracts..."
	@if [ ! -d "contracts/node_modules" ]; then \
		echo "Installing Hardhat dependencies..."; \
		cd contracts && npm install; \
	fi
	cd contracts && npx hardhat compile
	@echo "✓ Contracts compiled"

# Deploy contracts to local network
contracts-deploy-local:
	@echo "Deploying contracts to local Rootstock..."
	cd contracts && npx hardhat run scripts/deploy.js --network rskRegtest

# Run the voting demo
demo-voting:
	@echo "Running voting demo..."
	@if [ ! -f "rsk-zk-cli" ]; then \
		make build; \
	fi
	go run examples/voting-client/main.go

# Generate example proofs
generate-examples:
	@echo "Generating example proofs..."
	@mkdir -p examples/outputs
	./rsk-zk-cli zk generate --circuit vote \
		--witness examples/inputs/vote-witness.json \
		--public examples/inputs/vote-public.json \
		--out examples/outputs/vote-proof.json
	@echo "✓ Example proofs generated in examples/outputs/"

# Verify example proofs
verify-examples:
	@echo "Verifying example proofs..."
	./rsk-zk-cli zk verify --circuit vote \
		--proof examples/outputs/vote-proof.json \
		--public examples/outputs/vote-proof.json.public.json
	@echo "✓ Proofs verified"

# Check dependencies are installed
check-deps:
	@echo "Checking dependencies..."
	@go version || (echo "Go is not installed" && exit 1)
	@echo "✓ Go is installed"
	@if [ -d "contracts" ]; then \
		node --version || (echo "Node.js is not installed (needed for contracts)" && exit 1); \
		echo "✓ Node.js is installed"; \
	fi

# Full setup from scratch
setup-all: deps build setup-keys contracts
	@echo ""
	@echo "✅ Full setup complete!"
	@echo "   - Dependencies downloaded"
	@echo "   - CLI built"
	@echo "   - ZK keys generated"
	@echo "   - Contracts compiled"
	@echo ""
	@echo "Try: make demo-voting"
