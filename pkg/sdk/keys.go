package sdk

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/consensys/gnark/backend/groth16"
)

// KeyManager handles loading and caching of circuit keys
type KeyManager struct {
	config *Config
	cache  map[CircuitID]*KeyPair
	mu     sync.RWMutex
}

// NewKeyManager creates a new key manager
func NewKeyManager(config *Config) *KeyManager {
	return &KeyManager{
		config: config,
		cache:  make(map[CircuitID]*KeyPair),
	}
}

// LoadKeys loads proving and verifying keys for a circuit
func (km *KeyManager) LoadKeys(circuit CircuitID) (*KeyPair, error) {
	// Check cache first
	if km.config.CacheKeys {
		km.mu.RLock()
		if kp, ok := km.cache[circuit]; ok {
			km.mu.RUnlock()
			return kp, nil
		}
		km.mu.RUnlock()
	}

	// Load from disk
	kp, err := km.loadKeysFromDisk(circuit)
	if err != nil {
		return nil, err
	}

	// Cache if enabled
	if km.config.CacheKeys {
		km.mu.Lock()
		km.cache[circuit] = kp
		km.mu.Unlock()
	}

	return kp, nil
}

// loadKeysFromDisk reads keys from the filesystem
func (km *KeyManager) loadKeysFromDisk(circuit CircuitID) (*KeyPair, error) {
	circuitDir := filepath.Join(km.config.KeysDir, string(circuit))

	// Check if directory exists
	if _, err := os.Stat(circuitDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("%w: %s", ErrKeyNotFound, circuitDir)
	}

	// Load metadata
	metaPath := filepath.Join(circuitDir, "meta.json")
	meta, err := km.loadMetadata(metaPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load metadata: %w", err)
	}

	// Validate metadata
	if err := km.validateMetadata(meta); err != nil {
		return nil, fmt.Errorf("invalid metadata: %w", err)
	}

	// Load proving key
	pkPath := filepath.Join(circuitDir, "proving.key")
	pk, err := km.loadProvingKey(pkPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load proving key: %w", err)
	}

	// Load verifying key
	vkPath := filepath.Join(circuitDir, "verifying.key")
	vk, err := km.loadVerifyingKey(vkPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load verifying key: %w", err)
	}

	return &KeyPair{
		ProvingKey:   pk,
		VerifyingKey: vk,
		Meta:         *meta,
	}, nil
}

// loadMetadata reads and parses key metadata
func (km *KeyManager) loadMetadata(path string) (*KeyMetadata, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var meta KeyMetadata
	if err := json.Unmarshal(data, &meta); err != nil {
		return nil, err
	}

	return &meta, nil
}

// validateMetadata checks if metadata is compatible with current SDK
func (km *KeyManager) validateMetadata(meta *KeyMetadata) error {
	// Check curve compatibility
	expectedCurve := km.config.Curve.String()
	if meta.Curve != expectedCurve {
		return fmt.Errorf("%w: expected curve %s, got %s",
			ErrKeyVersionMismatch, expectedCurve, meta.Curve)
	}

	// Check scheme
	if meta.Scheme != "groth16" {
		return fmt.Errorf("%w: unsupported scheme %s",
			ErrKeyVersionMismatch, meta.Scheme)
	}

	// Note: In production, you'd want to check gnark version compatibility here
	// For now, we log a warning if versions don't match exactly

	return nil
}

// loadProvingKey reads a proving key from disk
func (km *KeyManager) loadProvingKey(path string) (groth16.ProvingKey, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	pk := groth16.NewProvingKey(km.config.Curve)
	_, err = pk.ReadFrom(file)
	if err != nil {
		return nil, err
	}

	return pk, nil
}

// loadVerifyingKey reads a verifying key from disk
func (km *KeyManager) loadVerifyingKey(path string) (groth16.VerifyingKey, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	vk := groth16.NewVerifyingKey(km.config.Curve)
	_, err = vk.ReadFrom(file)
	if err != nil {
		return nil, err
	}

	return vk, nil
}

// SaveKeys saves a keypair to disk
func (km *KeyManager) SaveKeys(circuit CircuitID, kp *KeyPair) error {
	circuitDir := filepath.Join(km.config.KeysDir, string(circuit))

	// Create directory if it doesn't exist
	if err := os.MkdirAll(circuitDir, 0755); err != nil {
		return fmt.Errorf("failed to create keys directory: %w", err)
	}

	// Save proving key
	pkPath := filepath.Join(circuitDir, "proving.key")
	if err := km.saveProvingKey(pkPath, kp.ProvingKey); err != nil {
		return fmt.Errorf("failed to save proving key: %w", err)
	}

	// Save verifying key
	vkPath := filepath.Join(circuitDir, "verifying.key")
	if err := km.saveVerifyingKey(vkPath, kp.VerifyingKey); err != nil {
		return fmt.Errorf("failed to save verifying key: %w", err)
	}

	// Save metadata
	metaPath := filepath.Join(circuitDir, "meta.json")
	if err := km.saveMetadata(metaPath, &kp.Meta); err != nil {
		return fmt.Errorf("failed to save metadata: %w", err)
	}

	return nil
}

// saveProvingKey writes a proving key to disk
func (km *KeyManager) saveProvingKey(path string, pk groth16.ProvingKey) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = pk.WriteTo(file)
	return err
}

// saveVerifyingKey writes a verifying key to disk
func (km *KeyManager) saveVerifyingKey(path string, vk groth16.VerifyingKey) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = vk.WriteTo(file)
	return err
}

// saveMetadata writes metadata to disk as JSON
func (km *KeyManager) saveMetadata(path string, meta *KeyMetadata) error {
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// ClearCache removes all cached keys from memory
func (km *KeyManager) ClearCache() {
	km.mu.Lock()
	defer km.mu.Unlock()
	km.cache = make(map[CircuitID]*KeyPair)
}

// GetCachedCircuits returns a list of circuits currently cached
func (km *KeyManager) GetCachedCircuits() []CircuitID {
	km.mu.RLock()
	defer km.mu.RUnlock()

	circuits := make([]CircuitID, 0, len(km.cache))
	for circuit := range km.cache {
		circuits = append(circuits, circuit)
	}
	return circuits
}
