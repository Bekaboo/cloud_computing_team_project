package qrcode

import (
	"strings"
	"testing"
)

func TestEncodeV1(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "CC Team example",
			input:    "CC Team",
			expected: "0x66d92b800x5bc76d830x121a7fa60x51c111870x3a5f3ca30x8be36a130xedb223a0xfc8e98780x33bf50de0x2e8709700x545a2d0f0xecef7ae0x461175cd0xff132a",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Encode(tt.input)
			t.Logf("Encoded '%s' to: %s", tt.input, result)
			if err != nil {
				t.Fatalf("Encode failed: %v", err)
			}
			if result != tt.expected {
				t.Errorf("Expected:\n%s\nGot:\n%s", tt.expected, result)
			}
		})
	}
}

func TestEncodeV2(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "CC Team is awesome example",
			input:    "CC Team is awesome!",
			expected: "0x66ede8530xb3b981a10xed18e4040xa4a0026c0xd039db570x21976f0d0xed168440xfdce22bf0xd67e47ec0x2171a0600x2a1a95010x875f3f480x78347f130x886ccc430xc90f439a0x331f54900x7bbcbf030x20d731250xc555223e0x15858",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Encode(tt.input)
			if err != nil {
				t.Fatalf("Encode failed: %v", err)
			}
			if result != tt.expected {
				t.Errorf("Expected:\n%s\nGot:\n%s", tt.expected, result)
			}
			t.Logf("Encoded '%s' to: %s", tt.input, result)
		})
	}
}

func TestEncodeTooLong(t *testing.T) {
	input := "This message is way too long for our QR code implementation"
	_, err := Encode(input)
	if err == nil {
		t.Error("Expected error for message too long, got nil")
	}
	if !strings.Contains(err.Error(), "too long") {
		t.Errorf("Expected 'too long' error, got: %v", err)
	}
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	tests := []string{
		"A",
		"Test",
		"CC Team",
		"Hello World!",
		"1234567890",
		"CC Team is cool",
		"The quick brown fox",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			// Encode
			encoded, err := Encode(input)
			if err != nil {
				t.Fatalf("Encode failed: %v", err)
			}

			// Create a simple 32x32 matrix with the QR code at position (0,0)
			// This simulates the decode scenario without rotation
			hexData := createPaddedHexString(encoded, input)

			// Decode
			decoded, err := Decode(hexData)
			if err != nil {
				t.Fatalf("Decode failed: %v", err)
			}

			if decoded != input {
				t.Errorf("Round trip failed.\nInput:   '%s'\nDecoded: '%s'", input, decoded)
			}
		})
	}
}

func TestGeneratePayload(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantLen   int
		firstByte byte
	}{
		{
			name:      "Single character",
			input:     "A",
			wantLen:   3, // length(1) + char(1) + checksum(1)
			firstByte: 1,
		},
		{
			name:      "Test string",
			input:     "Test",
			wantLen:   9, // length(1) + 4*(char + checksum)
			firstByte: 4,
		},
		{
			name:      "CC Team",
			input:     "CC Team",
			wantLen:   15, // length(1) + 7*(char + checksum)
			firstByte: 7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := generatePayload(tt.input)

			if len(payload) != tt.wantLen {
				t.Errorf("Expected payload length %d, got %d", tt.wantLen, len(payload))
			}

			if payload[0] != tt.firstByte {
				t.Errorf("Expected first byte (length) %d, got %d", tt.firstByte, payload[0])
			}

			// Verify structure: length, then pairs of (char, checksum)
			for i := 0; i < len(tt.input); i++ {
				charByte := payload[1+i*2]
				checksumByte := payload[2+i*2]

				if charByte != tt.input[i] {
					t.Errorf("Character at index %d: expected %c (%d), got %d",
						i, tt.input[i], tt.input[i], charByte)
				}

				// Verify checksum is XOR of bits
				expectedChecksum := 0
				for b := range 8 {
					expectedChecksum ^= int((charByte >> b) & 1)
				}

				if int(checksumByte) != expectedChecksum {
					t.Errorf("Checksum at index %d: expected %d, got %d",
						i, expectedChecksum, checksumByte)
				}
			}
		})
	}
}

func TestIsReserved(t *testing.T) {
	tests := []struct {
		name     string
		row      int
		col      int
		size     int
		reserved bool
	}{
		// Position detection patterns
		{"top-left corner", 0, 0, 21, true},
		{"top-left area", 5, 5, 21, true},
		{"top-right corner", 0, 20, 21, true},
		{"bottom-left corner", 20, 0, 21, true},

		// Timing patterns
		{"timing row", 6, 10, 21, true},
		{"timing col", 10, 6, 21, true},

		// Alignment pattern (version 2)
		{"alignment center v2", 18, 18, 25, true},
		{"alignment area v2", 17, 19, 25, true},
		{"alignment outside v1", 18, 18, 21, false},

		// Data area
		{"data area", 10, 10, 21, false},
		{"data area v2", 12, 12, 25, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isReserved(tt.row, tt.col, tt.size)
			if result != tt.reserved {
				t.Errorf("isReserved(%d, %d, %d) = %v, want %v",
					tt.row, tt.col, tt.size, result, tt.reserved)
			}
		})
	}
}

func TestMatrixToHexAndBack(t *testing.T) {
	// Create a simple 21x21 matrix with a pattern
	matrix := make([][]int, 21)
	for i := range matrix {
		matrix[i] = make([]int, 21)
		for j := range matrix[i] {
			matrix[i][j] = (i + j) % 2
		}
	}

	// Convert to hex
	hexStr := matrixToHex(matrix, 21)

	if hexStr == "" {
		t.Fatal("matrixToHex returned empty string")
	}

	// Convert back
	result, err := hexToMatrix(hexStr, 21)
	if err != nil {
		t.Fatalf("hexToMatrix failed: %v", err)
	}

	// Verify dimensions
	if len(result) != 21 {
		t.Errorf("Expected 21 rows, got %d", len(result))
	}

	// Verify content
	for i := range v1Size {
		for j := range v1Size {
			if result[i][j] != matrix[i][j] {
				t.Errorf("Mismatch at [%d][%d]: expected %d, got %d",
					i, j, matrix[i][j], result[i][j])
			}
		}
	}
}

func TestDecodePayload(t *testing.T) {
	tests := []struct {
		name     string
		payload  []byte
		expected string
	}{
		{
			name:     "Single character",
			payload:  []byte{1, 'A', 0},
			expected: "A",
		},
		{
			name:     "Multiple characters",
			payload:  []byte{4, 'T', 1, 'e', 0, 's', 1, 't', 0},
			expected: "Test",
		},
		{
			name:     "Empty message",
			payload:  []byte{0},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := decodePayload(tt.payload)
			if result != tt.expected {
				t.Errorf("Expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}

// Helper function to create a padded 32x32 hex string for testing
func createPaddedHexString(qrHex, original string) string {
	// For simplicity, we'll embed the QR code at top-left of a 32x32 matrix
	// This is a simplified version - in reality you'd need to properly
	// convert the QR hex to a matrix, pad it to 32x32, and convert back

	// Determine QR size
	qrSize := 21
	if len(original) > 13 {
		qrSize = 25
	}

	// Parse the QR hex into a matrix
	qrMatrix, err := hexToMatrix(qrHex, qrSize)
	if err != nil {
		return qrHex // fallback
	}

	// Create 32x32 matrix
	matrix := make([][]int, 32)
	for i := range matrix {
		matrix[i] = make([]int, 32)
		for j := range matrix[i] {
			if i < qrSize && j < qrSize {
				matrix[i][j] = qrMatrix[i][j]
			} else {
				// Random padding (alternating pattern for simplicity)
				matrix[i][j] = (i + j) % 2
			}
		}
	}

	return matrixToHex(matrix, 32)
}

func BenchmarkEncode(b *testing.B) {
	messages := []string{
		"Test",
		"CC Team",
		"Hello World!",
		"CC Team is awesome!",
	}

	for _, msg := range messages {
		b.Run(msg, func(b *testing.B) {
			for b.Loop() {
				_, err := Encode(msg)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkDecode(b *testing.B) {
	// Pre-encode some test data
	encoded, _ := Encode("CC Team")
	hexData := createPaddedHexString(encoded, "CC Team")

	for b.Loop() {
		_, err := Decode(hexData)
		if err != nil {
			b.Fatal(err)
		}
	}
}
