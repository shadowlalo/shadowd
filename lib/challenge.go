package lib

import (
	"encoding/binary"

	"golang.org/x/crypto/sha3"
)

// GenerateChallenge creates a deterministic challenge for a given block height
// Uses SHAKE-256 (SHA-3 XOF) for ASIC resistance
func GenerateChallenge(prevBlockHash string, blockHeight uint64, timestamp int64) [32]byte {
	// Floor timestamp to 10-second blocks to prevent grinding
	floorTimestamp := (timestamp / 10) * 10

	// Create SHAKE-256 instance
	shake := sha3.NewShake256()

	// Write inputs: prevBlockHash || blockHeight || floorTimestamp
	shake.Write([]byte(prevBlockHash))

	heightBytes := make([]byte, 8)
	binary.LittleEndian.PutUint64(heightBytes, blockHeight)
	shake.Write(heightBytes)

	timestampBytes := make([]byte, 8)
	binary.LittleEndian.PutUint64(timestampBytes, uint64(floorTimestamp))
	shake.Write(timestampBytes)

	// Read 32 bytes (256 bits) of output
	var challenge [32]byte
	shake.Read(challenge[:])

	return challenge
}

// GetCurrentChallenge computes the challenge for the current block height
// Uses PREVIOUS block's timestamp to ensure determinism across all nodes
func (bc *Blockchain) GetCurrentChallenge() [32]byte {
	bc.chainLock.RLock()
	defer bc.chainLock.RUnlock()

	prevHash := ""
	height := uint64(0)
	prevTimestamp := int64(0)

	if len(bc.blocks) > 0 {
		lastBlock := bc.blocks[len(bc.blocks)-1]
		prevHash = lastBlock.Hash
		height = lastBlock.Index + 1
		prevTimestamp = lastBlock.Timestamp
	}

	// Use PREVIOUS block's timestamp, not current time
	// This ensures all nodes calculate the same challenge
	return GenerateChallenge(prevHash, height, prevTimestamp)
}

// GetChallengeForBlock computes the expected challenge for a specific block
// Uses PREVIOUS block's timestamp to ensure determinism
func (bc *Blockchain) GetChallengeForBlock(block *Block) [32]byte {
	if block.Index == 0 {
		// Genesis block has no challenge
		return [32]byte{}
	}

	// Get previous block
	prevBlock := bc.GetBlock(block.Index - 1)
	if prevBlock == nil {
		// If we can't find previous block, return zero challenge
		return [32]byte{}
	}

	// Use PREVIOUS block's timestamp, not the current block's timestamp
	// This ensures all nodes calculate the same challenge regardless of when they validate
	return GenerateChallenge(prevBlock.Hash, block.Index, prevBlock.Timestamp)
}
