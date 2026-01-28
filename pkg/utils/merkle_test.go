package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMerkleTree(t *testing.T) {
	t.Run("create tree with single leaf", func(t *testing.T) {
		leaves := []string{"leaf1"}
		tree, err := NewMerkleTree(leaves, 3)
		require.NoError(t, err)
		assert.NotEmpty(t, tree.Root)
		assert.Equal(t, 8, len(tree.Leaves)) // 2^3 = 8
	})

	t.Run("create tree with multiple leaves", func(t *testing.T) {
		leaves := []string{"leaf1", "leaf2", "leaf3", "leaf4"}
		tree, err := NewMerkleTree(leaves, 3)
		require.NoError(t, err)
		assert.NotEmpty(t, tree.Root)
		assert.Equal(t, 8, len(tree.Leaves))
	})

	t.Run("empty leaves should error", func(t *testing.T) {
		leaves := []string{}
		_, err := NewMerkleTree(leaves, 3)
		assert.Error(t, err)
	})
}

func TestMerkleProof(t *testing.T) {
	leaves := []string{"voter1", "voter2", "voter3", "voter4"}
	tree, err := NewMerkleTree(leaves, 3)
	require.NoError(t, err)

	t.Run("get proof for first leaf", func(t *testing.T) {
		path, indices, err := tree.GetProof(0)
		require.NoError(t, err)
		assert.Equal(t, 3, len(path))
		assert.Equal(t, 3, len(indices))

		// Verify the proof
		valid := VerifyProof(leaves[0], path, indices, tree.Root)
		assert.True(t, valid)
	})

	t.Run("get proof for middle leaf", func(t *testing.T) {
		path, indices, err := tree.GetProof(2)
		require.NoError(t, err)
		assert.Equal(t, 3, len(path))

		// Verify the proof
		valid := VerifyProof(leaves[2], path, indices, tree.Root)
		assert.True(t, valid)
	})

	t.Run("invalid index should error", func(t *testing.T) {
		_, _, err := tree.GetProof(100)
		assert.Error(t, err)
	})

	t.Run("proof with wrong root fails", func(t *testing.T) {
		path, indices, _ := tree.GetProof(0)
		valid := VerifyProof(leaves[0], path, indices, "wrong_root")
		assert.False(t, valid)
	})
}

func TestHashFunctions(t *testing.T) {
	t.Run("hash leaf", func(t *testing.T) {
		hash := HashLeaf("test_data")
		assert.NotEmpty(t, hash)
	})

	t.Run("compute nullifier", func(t *testing.T) {
		nullifier := ComputeNullifier("voter_secret_123")
		assert.NotEmpty(t, nullifier)
	})

	t.Run("same input produces same hash", func(t *testing.T) {
		hash1 := HashLeaf("data")
		hash2 := HashLeaf("data")
		assert.Equal(t, hash1, hash2)
	})

	t.Run("different inputs produce different hashes", func(t *testing.T) {
		hash1 := HashLeaf("data1")
		hash2 := HashLeaf("data2")
		assert.NotEqual(t, hash1, hash2)
	})
}

func TestHashPair(t *testing.T) {
	t.Run("hash pair consistency", func(t *testing.T) {
		hash1 := hashPair("left", "right")
		hash2 := hashPair("left", "right")
		assert.Equal(t, hash1, hash2)
	})

	t.Run("hash pair is deterministic", func(t *testing.T) {
		hash1 := hashPair("a", "b")
		hash2 := hashPair("a", "b")
		assert.Equal(t, hash1, hash2)
	})
}
