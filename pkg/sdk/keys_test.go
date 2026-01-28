package sdk

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKeyManager(t *testing.T) {
	// Create temporary directory for test keys
	tmpDir := t.TempDir()

	config := &Config{
		KeysDir:   tmpDir,
		Curve:     ecc.BN254,
		CacheKeys: true,
	}

	km := NewKeyManager(config)
	assert.NotNil(t, km)
}

func TestKeyManagerCache(t *testing.T) {
	config := &Config{
		KeysDir:   "test_keys",
		Curve:     ecc.BN254,
		CacheKeys: true,
	}

	km := NewKeyManager(config)

	// Initially no cached circuits
	circuits := km.GetCachedCircuits()
	assert.Empty(t, circuits)

	// Clear cache should not error
	km.ClearCache()
	circuits = km.GetCachedCircuits()
	assert.Empty(t, circuits)
}

func TestKeyMetadataValidation(t *testing.T) {
	tmpDir := t.TempDir()

	config := &Config{
		KeysDir:   tmpDir,
		Curve:     ecc.BN254,
		CacheKeys: false,
	}

	km := NewKeyManager(config)

	t.Run("valid metadata", func(t *testing.T) {
		meta := &KeyMetadata{
			Circuit:            CircuitTransfer,
			GnarkVersion:       "v0.11.0",
			GnarkCryptoVersion: "v0.14.0",
			Curve:              "bn254",
			Scheme:             "groth16",
			GeneratedAt:        time.Now(),
			ConstraintCount:    100,
		}

		err := km.validateMetadata(meta)
		assert.NoError(t, err)
	})

	t.Run("wrong curve", func(t *testing.T) {
		meta := &KeyMetadata{
			Circuit: CircuitTransfer,
			Curve:   "bls12_381",
			Scheme:  "groth16",
		}

		err := km.validateMetadata(meta)
		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrKeyVersionMismatch)
	})

	t.Run("unsupported scheme", func(t *testing.T) {
		meta := &KeyMetadata{
			Circuit: CircuitTransfer,
			Curve:   "bn254",
			Scheme:  "plonk",
		}

		err := km.validateMetadata(meta)
		assert.Error(t, err)
		assert.ErrorIs(t, err, ErrKeyVersionMismatch)
	})
}

func TestKeyManagerLoadKeysNotFound(t *testing.T) {
	tmpDir := t.TempDir()

	config := &Config{
		KeysDir:   tmpDir,
		Curve:     ecc.BN254,
		CacheKeys: false,
	}

	km := NewKeyManager(config)

	// Try to load non-existent keys
	_, err := km.LoadKeys(CircuitTransfer)
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrKeyNotFound)
}

func TestKeyManagerSaveAndLoadMetadata(t *testing.T) {
	tmpDir := t.TempDir()
	circuitDir := filepath.Join(tmpDir, string(CircuitVote))
	err := os.MkdirAll(circuitDir, 0755)
	require.NoError(t, err)

	config := &Config{
		KeysDir:   tmpDir,
		Curve:     ecc.BN254,
		CacheKeys: false,
	}

	km := NewKeyManager(config)

	// Create and save metadata
	originalMeta := &KeyMetadata{
		Circuit:            CircuitVote,
		GnarkVersion:       "v0.11.0",
		GnarkCryptoVersion: "v0.14.0",
		Curve:              "bn254",
		Scheme:             "groth16",
		GeneratedAt:        time.Now(),
		ConstraintCount:    500,
	}

	metaPath := filepath.Join(circuitDir, "meta.json")
	err = km.saveMetadata(metaPath, originalMeta)
	require.NoError(t, err)

	// Load metadata
	loadedMeta, err := km.loadMetadata(metaPath)
	require.NoError(t, err)

	// Verify
	assert.Equal(t, originalMeta.Circuit, loadedMeta.Circuit)
	assert.Equal(t, originalMeta.GnarkVersion, loadedMeta.GnarkVersion)
	assert.Equal(t, originalMeta.ConstraintCount, loadedMeta.ConstraintCount)
	assert.WithinDuration(t, originalMeta.GeneratedAt, loadedMeta.GeneratedAt, time.Second)
}

func TestKeyManagerCacheBehavior(t *testing.T) {
	tmpDir := t.TempDir()

	t.Run("with caching enabled", func(t *testing.T) {
		config := &Config{
			KeysDir:   tmpDir,
			Curve:     ecc.BN254,
			CacheKeys: true,
		}

		km := NewKeyManager(config)
		
		// Initially empty
		assert.Empty(t, km.GetCachedCircuits())

		// Clear should work
		km.ClearCache()
		assert.Empty(t, km.GetCachedCircuits())
	})

	t.Run("with caching disabled", func(t *testing.T) {
		config := &Config{
			KeysDir:   tmpDir,
			Curve:     ecc.BN254,
			CacheKeys: false,
		}

		km := NewKeyManager(config)
		
		// Should always be empty since caching is off
		assert.Empty(t, km.GetCachedCircuits())
	})
}
