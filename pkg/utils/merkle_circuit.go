// Package utils provides circuit-compatible Merkle trees
package utils

import (
	"fmt"
	"math/big"
)

// MerkleTreeCircuit represents a Merkle tree using circuit-compatible hashing (MiMC)
type MerkleTreeCircuit struct {
	Leaves []*big.Int
	Depth  int
	Root   *big.Int
}

// NewMerkleTreeCircuit creates a Merkle tree using MiMC hashing
func NewMerkleTreeCircuit(leaves []*big.Int, depth int) (*MerkleTreeCircuit, error) {
	if len(leaves) == 0 {
		return nil, fmt.Errorf("at least one leaf required")
	}

	// Pad leaves to fill the tree depth
	paddedLeaves := make([]*big.Int, 1<<depth)
	copy(paddedLeaves, leaves)
	
	// Fill remaining slots with zero
	zero := big.NewInt(0)
	for i := len(leaves); i < len(paddedLeaves); i++ {
		paddedLeaves[i] = new(big.Int).Set(zero)
	}

	// Build tree bottom-up using MiMC
	currentLevel := paddedLeaves
	for level := 0; level < depth; level++ {
		nextLevel := make([]*big.Int, len(currentLevel)/2)
		for i := 0; i < len(nextLevel); i++ {
			left := currentLevel[2*i]
			right := currentLevel[2*i+1]
			nextLevel[i] = HashPairCircuit(left, right)
		}
		currentLevel = nextLevel
	}

	return &MerkleTreeCircuit{
		Leaves: paddedLeaves,
		Depth:  depth,
		Root:   currentLevel[0],
	}, nil
}

// GetProofCircuit returns the Merkle proof for a leaf at the given index
func (mt *MerkleTreeCircuit) GetProofCircuit(index int) (path []*big.Int, indices []uint64, error error) {
	if index < 0 || index >= len(mt.Leaves) {
		return nil, nil, fmt.Errorf("index out of bounds")
	}

	path = make([]*big.Int, mt.Depth)
	indices = make([]uint64, mt.Depth)

	// Rebuild tree to extract siblings
	currentLevel := mt.Leaves
	currentIndex := index

	for level := 0; level < mt.Depth; level++ {
		// Determine sibling index
		var siblingIndex int
		if currentIndex%2 == 0 {
			siblingIndex = currentIndex + 1
			indices[level] = 0 // Current is left
		} else {
			siblingIndex = currentIndex - 1
			indices[level] = 1 // Current is right
		}

		// Store sibling
		if siblingIndex < len(currentLevel) {
			path[level] = currentLevel[siblingIndex]
		} else {
			path[level] = big.NewInt(0)
		}

		// Move up to parent level
		nextLevel := make([]*big.Int, len(currentLevel)/2)
		for i := 0; i < len(nextLevel); i++ {
			left := currentLevel[2*i]
			right := currentLevel[2*i+1]
			nextLevel[i] = HashPairCircuit(left, right)
		}
		currentLevel = nextLevel
		currentIndex = currentIndex / 2
	}

	return path, indices, nil
}

// VerifyProofCircuit verifies a Merkle proof using MiMC
func VerifyProofCircuit(leaf *big.Int, path []*big.Int, indices []uint64, root *big.Int) bool {
	currentHash := new(big.Int).Set(leaf)
	
	for i := 0; i < len(path); i++ {
		var left, right *big.Int
		if indices[i] == 0 {
			// Current is left child
			left = currentHash
			right = path[i]
		} else {
			// Current is right child
			left = path[i]
			right = currentHash
		}
		currentHash = HashPairCircuit(left, right)
	}
	
	return currentHash.Cmp(root) == 0
}
