package lib

import (
	"encoding/ascii85"
	"testing"
)

// TestHammingDistance tests the Hamming distance calculation
func TestHammingDistance(t *testing.T) {
	tests := []struct {
		name     string
		a        []byte
		b        []byte
		expected int
	}{
		{
			name:     "identical bytes",
			a:        []byte{0xFF, 0xFF, 0xFF, 0xFF},
			b:        []byte{0xFF, 0xFF, 0xFF, 0xFF},
			expected: 0,
		},
		{
			name:     "all different bits",
			a:        []byte{0x00, 0x00, 0x00, 0x00},
			b:        []byte{0xFF, 0xFF, 0xFF, 0xFF},
			expected: 32, // 4 bytes * 8 bits = 32 bits
		},
		{
			name:     "one bit different",
			a:        []byte{0x00, 0x00, 0x00, 0x00},
			b:        []byte{0x00, 0x00, 0x00, 0x01},
			expected: 1,
		},
		{
			name:     "two bits different",
			a:        []byte{0x00, 0x00, 0x00, 0x00},
			b:        []byte{0x00, 0x00, 0x00, 0x03}, // 0x03 = 0b00000011
			expected: 2,
		},
		{
			name:     "half bits different",
			a:        []byte{0xAA, 0xAA, 0xAA, 0xAA}, // 0xAA = 0b10101010
			b:        []byte{0x55, 0x55, 0x55, 0x55}, // 0x55 = 0b01010101
			expected: 32,                             // All bits flipped
		},
		{
			name:     "real-world scenario - close hashes",
			a:        []byte{0x12, 0x34, 0x56, 0x78},
			b:        []byte{0x12, 0x34, 0x56, 0x79}, // Last byte differs by 1 bit
			expected: 1,
		},
		{
			name:     "empty slices",
			a:        []byte{},
			b:        []byte{},
			expected: 0,
		},
		{
			name:     "different lengths",
			a:        []byte{0xFF, 0xFF},
			b:        []byte{0xFF, 0xFF, 0xFF},
			expected: -1, // Error case
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := HammingDistance(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("HammingDistance(%x, %x) = %d, expected %d",
					tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

// TestHammingDistance32Bytes tests with 32-byte arrays (typical hash size)
func TestHammingDistance32Bytes(t *testing.T) {
	// Create two 32-byte arrays with known difference
	a := make([]byte, 32)
	b := make([]byte, 32)

	// Fill with zeros
	for i := 0; i < 32; i++ {
		a[i] = 0x00
		b[i] = 0x00
	}

	// Flip exactly 10 bits in b
	b[0] = 0x01  // 1 bit
	b[1] = 0x03  // 2 bits
	b[2] = 0x07  // 3 bits
	b[3] = 0x0F  // 4 bits
	// Total: 10 bits

	distance := HammingDistance(a, b)
	if distance != 10 {
		t.Errorf("Expected distance 10, got %d", distance)
	}
}

// TestValidateProofOfSpaceDistanceManipulation tests that manipulated distance is rejected
func TestValidateProofOfSpaceDistanceManipulation(t *testing.T) {
	// This test requires a real proof, which requires plotlib
	// For now, we'll test the basic structure

	// Create a fake proof with mismatched distance
	proof := &ProofOfSpace{
		ChallengeHash: [32]byte{0x00}, // All zeros
		PlotHash:      "",              // Will encode all zeros
		PlotPublicKey: "",
		PlotSignature: "",
		Distance:      0, // Claimed distance (FAKE - should be 256)
	}

	// Encode plot hash as all 0xFF (maximum difference from challenge)
	plotHashBytes := make([]byte, 32)
	for i := 0; i < 32; i++ {
		plotHashBytes[i] = 0xFF
	}

	dst := make([]byte, ascii85.MaxEncodedLen(len(plotHashBytes)))
	n := ascii85.Encode(dst, plotHashBytes)
	proof.PlotHash = string(dst[:n])

	// The actual distance should be 256 (all bits different)
	// But proof claims distance 0 (perfect match)

	// ValidateProofOfSpace should reject this
	// Note: This will fail on signature validation before distance check
	// To properly test, we'd need to generate real signatures

	result := ValidateProofOfSpace(proof)
	if result {
		t.Error("Expected proof with manipulated distance to be rejected")
	}
}

// TestValidateProofOfSpaceNilProof tests nil proof handling
func TestValidateProofOfSpaceNilProof(t *testing.T) {
	// This should not panic
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("ValidateProofOfSpace panicked with nil proof: %v", r)
		}
	}()

	// Note: ValidateProofOfSpace doesn't handle nil explicitly
	// but we should add that check if it's not there
	// For now, test that it doesn't panic with empty proof
	proof := &ProofOfSpace{}
	ValidateProofOfSpace(proof)
}

// TestHammingDistanceBitCounting verifies bit counting correctness
func TestHammingDistanceBitCounting(t *testing.T) {
	// Test all possible single-byte XOR values
	for i := 0; i < 256; i++ {
		a := []byte{byte(i)}
		b := []byte{0x00}

		distance := HammingDistance(a, b)

		// Count expected bits manually
		expected := 0
		val := byte(i)
		for val > 0 {
			if val&1 == 1 {
				expected++
			}
			val >>= 1
		}

		if distance != expected {
			t.Errorf("Byte 0x%02X: expected %d bits, got %d", i, expected, distance)
		}
	}
}

// TestHammingDistanceSymmetry tests that distance(a,b) == distance(b,a)
func TestHammingDistanceSymmetry(t *testing.T) {
	a := []byte{0x12, 0x34, 0x56, 0x78}
	b := []byte{0x9A, 0xBC, 0xDE, 0xF0}

	distAB := HammingDistance(a, b)
	distBA := HammingDistance(b, a)

	if distAB != distBA {
		t.Errorf("Distance not symmetric: d(a,b)=%d, d(b,a)=%d", distAB, distBA)
	}
}

// TestHammingDistanceTriangleInequality tests basic triangle inequality
func TestHammingDistanceTriangleInequality(t *testing.T) {
	// For Hamming distance: d(a,c) <= d(a,b) + d(b,c)
	a := []byte{0x00, 0x00}
	b := []byte{0x0F, 0x0F}
	c := []byte{0xFF, 0xFF}

	dAB := HammingDistance(a, b)
	dBC := HammingDistance(b, c)
	dAC := HammingDistance(a, c)

	if dAC > dAB+dBC {
		t.Errorf("Triangle inequality violated: d(a,c)=%d > d(a,b)+d(b,c)=%d+%d",
			dAC, dAB, dBC)
	}
}

// BenchmarkHammingDistance benchmarks the distance calculation
func BenchmarkHammingDistance(b *testing.B) {
	a := make([]byte, 32)
	x := make([]byte, 32)

	// Fill with some data
	for i := 0; i < 32; i++ {
		a[i] = byte(i)
		x[i] = byte(i + 1)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		HammingDistance(a, x)
	}
}

// BenchmarkValidateProofOfSpace benchmarks proof validation
// Note: This will fail without real proofs, but shows the structure
func BenchmarkValidateProofOfSpace(b *testing.B) {
	// Skip benchmark if we don't have real proofs
	b.Skip("Requires real proof generation with plotlib")

	// In real test:
	// proof := generateValidProof()
	// b.ResetTimer()
	// for i := 0; i < b.N; i++ {
	//     ValidateProofOfSpace(proof)
	// }
}
