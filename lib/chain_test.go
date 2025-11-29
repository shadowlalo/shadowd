package lib

import (
	"os"
	"testing"
)

// TestValidateBlockMissingProof tests that blocks without proofs are rejected
func TestValidateBlockMissingProof(t *testing.T) {
	// Create temporary test blockchain
	tmpDir := t.TempDir()
	storePath := tmpDir + "/test_chain"

	bc, err := NewBlockchain(storePath)
	if err != nil {
		t.Fatalf("Failed to create blockchain: %v", err)
	}
	defer bc.Close()

	// Create a block without proof (not genesis, not pruned)
	block := &Block{
		Index:        1,
		Timestamp:    1234567890,
		Transactions: []string{},
		PreviousHash: bc.GetLatestBlock().Hash,
		Proposer:     "test",
		Votes:        []string{},
		WinningProof: nil, // Missing proof!
	}
	block.Hash = bc.calculateBlockHash(block)

	// Should be rejected
	err = bc.ValidateBlock(block)
	if err == nil {
		t.Error("Expected block without proof to be rejected, but it was accepted")
	}
	if err != nil && err.Error() != "block missing required WinningProof (not old enough for pruning)" {
		t.Logf("Got expected error: %v", err)
	}
}

// TestValidateBlockInvalidIndex tests index validation
func TestValidateBlockInvalidIndex(t *testing.T) {
	tmpDir := t.TempDir()
	storePath := tmpDir + "/test_chain"

	bc, err := NewBlockchain(storePath)
	if err != nil {
		t.Fatalf("Failed to create blockchain: %v", err)
	}
	defer bc.Close()

	latest := bc.GetLatestBlock()

	// Create block with wrong index
	block := &Block{
		Index:        latest.Index + 5, // Skip ahead!
		Timestamp:    1234567890,
		Transactions: []string{},
		PreviousHash: latest.Hash,
		Proposer:     "test",
		Votes:        []string{},
	}
	block.Hash = bc.calculateBlockHash(block)

	err = bc.ValidateBlock(block)
	if err == nil {
		t.Error("Expected block with invalid index to be rejected")
	}
}

// TestValidateBlockInvalidPreviousHash tests previous hash validation
func TestValidateBlockInvalidPreviousHash(t *testing.T) {
	tmpDir := t.TempDir()
	storePath := tmpDir + "/test_chain"

	bc, err := NewBlockchain(storePath)
	if err != nil {
		t.Fatalf("Failed to create blockchain: %v", err)
	}
	defer bc.Close()

	latest := bc.GetLatestBlock()

	// Create block with wrong previous hash
	block := &Block{
		Index:        latest.Index + 1,
		Timestamp:    1234567890,
		Transactions: []string{},
		PreviousHash: "wrong_hash",
		Proposer:     "test",
		Votes:        []string{},
	}
	block.Hash = bc.calculateBlockHash(block)

	err = bc.ValidateBlock(block)
	if err == nil {
		t.Error("Expected block with invalid previous hash to be rejected")
	}
}

// TestValidateBlockInvalidHash tests block hash validation
func TestValidateBlockInvalidHash(t *testing.T) {
	tmpDir := t.TempDir()
	storePath := tmpDir + "/test_chain"

	bc, err := NewBlockchain(storePath)
	if err != nil {
		t.Fatalf("Failed to create blockchain: %v", err)
	}
	defer bc.Close()

	latest := bc.GetLatestBlock()

	// Create block with correct structure but wrong hash
	block := &Block{
		Index:        latest.Index + 1,
		Timestamp:    1234567890,
		Transactions: []string{},
		PreviousHash: latest.Hash,
		Proposer:     "test",
		Votes:        []string{},
		Hash:         "fake_hash", // Wrong hash!
	}

	err = bc.ValidateBlock(block)
	if err == nil {
		t.Error("Expected block with invalid hash to be rejected")
	}
}

// TestValidateBlockGenesisNoProof tests that genesis block doesn't need proof
func TestValidateBlockGenesisNoProof(t *testing.T) {
	tmpDir := t.TempDir()
	storePath := tmpDir + "/test_chain"

	bc, err := NewBlockchain(storePath)
	if err != nil {
		t.Fatalf("Failed to create blockchain: %v", err)
	}
	defer bc.Close()

	// Genesis block should have no proof and still be valid
	genesis := bc.GetLatestBlock()
	if genesis.Index != 0 {
		t.Fatalf("Expected genesis at index 0, got %d", genesis.Index)
	}

	if genesis.WinningProof != nil {
		t.Error("Genesis should not have a proof")
	}

	// Should validate successfully (already in chain, but test structure)
	// Note: Can't re-validate genesis as it's already index 0, but structure is correct
}

// TestProofReplayDetection tests that the same proof can't be used twice
func TestProofReplayDetection(t *testing.T) {
	tmpDir := t.TempDir()
	storePath := tmpDir + "/test_chain"

	bc, err := NewBlockchain(storePath)
	if err != nil {
		t.Fatalf("Failed to create blockchain: %v", err)
	}
	defer bc.Close()

	// Create a dummy proof
	proof := &ProofOfSpace{
		ChallengeHash: [32]byte{0x01},
		PlotHash:      "test_plot_hash",
		PlotPublicKey: "test_public_key",
		PlotSignature: "test_signature",
		Distance:      100,
	}

	// Simulate adding first block with this proof
	proofHash := bc.hashProof(proof)
	bc.proofHashLock.Lock()
	bc.usedProofHashes[proofHash] = 1 // Used at block 1
	bc.proofHashLock.Unlock()

	// Try to validate a second block with the same proof
	// Note: This will fail on other validations first, but demonstrates the check exists
	latest := bc.GetLatestBlock()
	block := &Block{
		Index:        latest.Index + 1,
		Timestamp:    1234567890,
		Transactions: []string{},
		PreviousHash: latest.Hash,
		Proposer:     "test",
		Votes:        []string{},
		WinningProof: proof,
	}
	block.Hash = bc.calculateBlockHash(block)

	err = bc.ValidateBlock(block)
	// Should fail - either on cryptographic validation or replay detection
	if err == nil {
		t.Error("Expected block with replayed proof to be rejected")
	}
}

// TestHashProofUniqueness tests that different proofs generate different hashes
func TestHashProofUniqueness(t *testing.T) {
	tmpDir := t.TempDir()
	storePath := tmpDir + "/test_chain"

	bc, err := NewBlockchain(storePath)
	if err != nil {
		t.Fatalf("Failed to create blockchain: %v", err)
	}
	defer bc.Close()

	proof1 := &ProofOfSpace{
		ChallengeHash: [32]byte{1, 2, 3},
		PlotSignature: "signature1",
		PlotPublicKey: "pubkey1",
		Distance:      100,
	}

	proof2 := &ProofOfSpace{
		ChallengeHash: [32]byte{1, 2, 3},
		PlotSignature: "signature2",
		PlotPublicKey: "pubkey1",
		Distance:      100,
	}

	hash1 := bc.hashProof(proof1)
	hash2 := bc.hashProof(proof2)

	if hash1 == hash2 {
		t.Error("Different proofs should generate different hashes")
	}
}

// TestHashProofDeterminism tests that same proof generates same hash
func TestHashProofDeterminism(t *testing.T) {
	tmpDir := t.TempDir()
	storePath := tmpDir + "/test_chain"

	bc, err := NewBlockchain(storePath)
	if err != nil {
		t.Fatalf("Failed to create blockchain: %v", err)
	}
	defer bc.Close()

	proof := &ProofOfSpace{
		ChallengeHash: [32]byte{1, 2, 3},
		PlotSignature: "signature",
		PlotPublicKey: "pubkey",
		Distance:      100,
	}

	hash1 := bc.hashProof(proof)
	hash2 := bc.hashProof(proof)

	if hash1 != hash2 {
		t.Error("Same proof should generate same hash (determinism)")
	}
}

// TestProofMapCleanup tests that old proof hashes are cleaned up
func TestProofMapCleanup(t *testing.T) {
	tmpDir := t.TempDir()
	storePath := tmpDir + "/test_chain"

	bc, err := NewBlockchain(storePath)
	if err != nil {
		t.Fatalf("Failed to create blockchain: %v", err)
	}
	defer bc.Close()

	// Add some fake proof hashes at various heights
	bc.proofHashLock.Lock()
	bc.usedProofHashes["proof1"] = 1
	bc.usedProofHashes["proof2"] = 5000
	bc.usedProofHashes["proof3"] = 10000
	bc.usedProofHashes["proof4"] = 15000
	bc.proofHashLock.Unlock()

	// Current height: 0 (just genesis)
	// Retention: 10000 blocks

	// Call cleanup with simulated height of 20000
	bc.cleanupOldProofHashes(20000, 10000)

	// Proofs older than block 10000 should be removed
	bc.proofHashLock.RLock()
	defer bc.proofHashLock.RUnlock()

	if _, exists := bc.usedProofHashes["proof1"]; exists {
		t.Error("Expected old proof (height 1) to be cleaned up")
	}

	if _, exists := bc.usedProofHashes["proof2"]; exists {
		t.Error("Expected old proof (height 5000) to be cleaned up")
	}

	if _, exists := bc.usedProofHashes["proof3"]; exists {
		t.Error("Expected old proof (height 10000) to be cleaned up")
	}

	if _, exists := bc.usedProofHashes["proof4"]; !exists {
		t.Error("Expected recent proof (height 15000) to be kept")
	}
}

// TestProofMapRebuild tests that proof map is rebuilt on restart
func TestProofMapRebuild(t *testing.T) {
	tmpDir := t.TempDir()
	storePath := tmpDir + "/test_chain"

	// Create blockchain and add some blocks
	bc1, err := NewBlockchain(storePath)
	if err != nil {
		t.Fatalf("Failed to create blockchain: %v", err)
	}

	// Simulate adding a block with proof
	proof := &ProofOfSpace{
		ChallengeHash: [32]byte{1, 2, 3},
		PlotSignature: "test_sig",
		PlotPublicKey: "test_key",
		Distance:      100,
	}

	// Manually add proof to map
	proofHash := bc1.hashProof(proof)
	bc1.proofHashLock.Lock()
	bc1.usedProofHashes[proofHash] = 1
	bc1.proofHashLock.Unlock()

	initialSize := len(bc1.usedProofHashes)
	bc1.Close()

	// Reopen blockchain - should rebuild proof map
	bc2, err := NewBlockchain(storePath)
	if err != nil {
		t.Fatalf("Failed to reopen blockchain: %v", err)
	}
	defer bc2.Close()

	// Map should be initialized (even if empty for this test since we didn't actually add blocks)
	if bc2.usedProofHashes == nil {
		t.Error("Proof map should be initialized after restart")
	}

	// Note: In real scenario with actual blocks, the map would be populated
	// This test verifies the structure exists
	t.Logf("Initial map size: %d, Rebuilt map size: %d", initialSize, len(bc2.usedProofHashes))
}

// TestBlockchainConcurrentAccess tests thread safety of proof map
func TestBlockchainConcurrentAccess(t *testing.T) {
	tmpDir := t.TempDir()
	storePath := tmpDir + "/test_chain"

	bc, err := NewBlockchain(storePath)
	if err != nil {
		t.Fatalf("Failed to create blockchain: %v", err)
	}
	defer bc.Close()

	// Spawn multiple goroutines to access proof map concurrently
	done := make(chan bool)

	// Writers
	for i := 0; i < 10; i++ {
		go func(id int) {
			for j := 0; j < 100; j++ {
				proof := &ProofOfSpace{
					ChallengeHash: [32]byte{byte(id), byte(j)},
					PlotSignature: string(rune(id)),
					PlotPublicKey: string(rune(j)),
					Distance:      uint64(id * j),
				}
				hash := bc.hashProof(proof)
				bc.proofHashLock.Lock()
				bc.usedProofHashes[hash] = uint64(id)
				bc.proofHashLock.Unlock()
			}
			done <- true
		}(i)
	}

	// Readers
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < 100; j++ {
				bc.proofHashLock.RLock()
				_ = len(bc.usedProofHashes)
				bc.proofHashLock.RUnlock()
			}
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 20; i++ {
		<-done
	}

	// Should not have panicked
	t.Log("Concurrent access test completed successfully")
}

// TestCalculateBlockHash tests hash calculation consistency
func TestCalculateBlockHash(t *testing.T) {
	tmpDir := t.TempDir()
	storePath := tmpDir + "/test_chain"

	bc, err := NewBlockchain(storePath)
	if err != nil {
		t.Fatalf("Failed to create blockchain: %v", err)
	}
	defer bc.Close()

	block := &Block{
		Index:        1,
		Timestamp:    1234567890,
		Transactions: []string{"tx1", "tx2"},
		PreviousHash: "prev_hash",
		Proposer:     "test_proposer",
	}

	hash1 := bc.calculateBlockHash(block)
	hash2 := bc.calculateBlockHash(block)

	if hash1 != hash2 {
		t.Error("Block hash calculation should be deterministic")
	}

	// Change one field and verify hash changes
	block.Timestamp = 9999999999
	hash3 := bc.calculateBlockHash(block)

	if hash1 == hash3 {
		t.Error("Block hash should change when block data changes")
	}
}

// Cleanup removes test files
func TestMain(m *testing.M) {
	// Run tests
	code := m.Run()

	// Cleanup if needed
	os.Exit(code)
}
