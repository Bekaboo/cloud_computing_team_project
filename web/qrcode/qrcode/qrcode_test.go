package qrcode

import (
	"strings"
	"testing"
)

func TestGeneratePayload(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []byte
	}{
		{
			name:  "Test example",
			input: "Test",
			expected: []byte{
				0b100,
				0b1010100,
				0b1,
				0b1100101,
				0b0,
				0b1110011,
				0b1,
				0b1110100,
				0b0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generatePayload(tt.input)
			lenResult := len(result)
			lenExpected := len(tt.expected)
			if lenResult != lenExpected {
				t.Errorf(
					"Expected len(result) = %d, got %d",
					lenExpected,
					lenResult,
				)
			}
			for i := range lenResult {
				if result[i] != tt.expected[i] {
					t.Errorf(
						"Byte mismatch at index %d: expected %d, got %d",
						i,
						tt.expected[i],
						result[i],
					)
				}
			}
		})
	}
}

func TestZigZagCoords(t *testing.T) {
	tests := []struct {
		name     string
		input    int
		expected [][2]int
	}{
		{
			name:  "Test zigzag V1",
			input: v1Size,
			expected: [][2]int{
				{20, 20},
				{20, 19},
				{19, 20},
				{19, 19},
				{18, 20},
				{18, 19},
				{17, 20},
				{17, 19},
				{16, 20},
				{16, 19},
				{15, 20},
				{15, 19},
				{14, 20},
				{14, 19},
				{13, 20},
				{13, 19},
				{12, 20},
				{12, 19},
				{11, 20},
				{11, 19},
				{10, 20},
				{10, 19},
				{9, 20},
				{9, 19},
				{8, 20},
				{8, 19},
				{8, 18},
				{8, 17},
				{9, 18},
				{9, 17},
				{10, 18},
				{10, 17},
				{11, 18},
				{11, 17},
				{12, 18},
				{12, 17},
				{13, 18},
				{13, 17},
				{14, 18},
				{14, 17},
				{15, 18},
				{15, 17},
				{16, 18},
				{16, 17},
				{17, 18},
				{17, 17},
				{18, 18},
				{18, 17},
				{19, 18},
				{19, 17},
				{20, 18},
				{20, 17},
				{20, 16},
				{20, 15},
				{19, 16},
				{19, 15},
				{18, 16},
				{18, 15},
				{17, 16},
				{17, 15},
				{16, 16},
				{16, 15},
				{15, 16},
				{15, 15},
				{14, 16},
				{14, 15},
				{13, 16},
				{13, 15},
				{12, 16},
				{12, 15},
				{11, 16},
				{11, 15},
				{10, 16},
				{10, 15},
				{9, 16},
				{9, 15},
				{8, 16},
				{8, 15},
				{8, 14},
				{8, 13},
				{9, 14},
				{9, 13},
				{10, 14},
				{10, 13},
				{11, 14},
				{11, 13},
				{12, 14},
				{12, 13},
				{13, 14},
				{13, 13},
				{14, 14},
				{14, 13},
				{15, 14},
				{15, 13},
				{16, 14},
				{16, 13},
				{17, 14},
				{17, 13},
				{18, 14},
				{18, 13},
				{19, 14},
				{19, 13},
				{20, 14},
				{20, 13},
				{20, 12},
				{20, 11},
				{19, 12},
				{19, 11},
				{18, 12},
				{18, 11},
				{17, 12},
				{17, 11},
				{16, 12},
				{16, 11},
				{15, 12},
				{15, 11},
				{14, 12},
				{14, 11},
				{13, 12},
				{13, 11},
				{12, 12},
				{12, 11},
				{11, 12},
				{11, 11},
				{10, 12},
				{10, 11},
				{9, 12},
				{9, 11},
				{8, 12},
				{8, 11},
				{7, 12},
				{7, 11},
				{5, 12},
				{5, 11},
				{4, 12},
				{4, 11},
				{3, 12},
				{3, 11},
				{2, 12},
				{2, 11},
				{1, 12},
				{1, 11},
				{0, 12},
				{0, 11},
				{0, 10},
				{0, 9},
				{1, 10},
				{1, 9},
				{2, 10},
				{2, 9},
				{3, 10},
				{3, 9},
				{4, 10},
				{4, 9},
				{5, 10},
				{5, 9},
				{7, 10},
				{7, 9},
				{8, 10},
				{8, 9},
				{9, 10},
				{9, 9},
				{10, 10},
				{10, 9},
				{11, 10},
				{11, 9},
				{12, 10},
				{12, 9},
				{13, 10},
				{13, 9},
				{14, 10},
				{14, 9},
				{15, 10},
				{15, 9},
				{16, 10},
				{16, 9},
				{17, 10},
				{17, 9},
				{18, 10},
				{18, 9},
				{19, 10},
				{19, 9},
				{20, 10},
				{20, 9},
				{12, 8},
				{12, 7},
				{11, 8},
				{11, 7},
				{10, 8},
				{10, 7},
				{9, 8},
				{9, 7},
				{8, 8},
				{8, 7},
				{8, 5},
				{8, 4},
				{9, 5},
				{9, 4},
				{10, 5},
				{10, 4},
				{11, 5},
				{11, 4},
				{12, 5},
				{12, 4},
				{12, 3},
				{12, 2},
				{11, 3},
				{11, 2},
				{10, 3},
				{10, 2},
				{9, 3},
				{9, 2},
				{8, 3},
				{8, 2},
				{8, 1},
				{8, 0},
				{9, 1},
				{9, 0},
				{10, 1},
				{10, 0},
				{11, 1},
				{11, 0},
				{12, 1},
				{12, 0},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := zigZagCoords(tt.input)
			lenResult := len(result)
			lenExpected := len(tt.expected)
			if lenResult != lenExpected {
				t.Errorf(
					"Expected len(result) = %d, got %d",
					lenExpected,
					lenResult,
				)
			}
			for i := range lenResult {
				if result[i] != tt.expected[i] {
					t.Errorf(
						"Mismatch index %d: expected %v, got %v",
						i,
						tt.expected[i],
						result[i],
					)
				}
			}
		})
	}
}

func TestEncodeV1WithoutLogisticMap(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "CC Team example",
			input:    "CC Team",
			expected: "0xfe03fc120xd06e82bb0x74b5dba70x2ec111070xfaafe00e0x8a05170x492f60x599912030x7d80003a0xff889100x4c00ba050x35d088ee0x964504120x1fca80",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matrix := deepCopy(v1Matrix)
			fillPayload(matrix, generatePayload(tt.input))
			result := matrixToHex(matrix)
			if result != tt.expected {
				t.Errorf("Expected:\n%s\nGot:\n%s", tt.expected, result)
			}
		})
	}
}

func TestEncodeV2WithoutLogisticMap(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "CC Team is awesome example",
			input:    "CC Team is awesome!",
			expected: "0xfe373fc10x38106e990x8bb740050xdba002ec0x10c907fa0xaafe00090xed8880x58d9a8c40x984117080xe20000x3240020b0xbc4140080xa8600ecc0xf80019440xff902b100x48918ba00xfd5d0070x6ee861410x42a22fe0x3800",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matrix := deepCopy(v2Matrix)
			fillPayload(matrix, generatePayload(tt.input))
			result := matrixToHex(matrix)
			if result != tt.expected {
				t.Errorf("Expected:\n%s\nGot:\n%s", tt.expected, result)
			}
		})
	}
}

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

func TestEncodeDecodeRoundTrip(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		rot      rotationDirection
		startRow int // First row of the embedded QR code matrix in the input matrix for decoding
		startCol int // First col of the embedded QR code matrix in the input matrix for decoding
	}{
		{
			"A rot0",
			"A",
			rot0,
			1,
			2,
		},
		{
			"A rot90",
			"A",
			rot90,
			1,
			2,
		},
		{
			"A rot180",
			"A",
			rot180,
			1,
			2,
		},
		{
			"A rot270",
			"A",
			rot270,
			1,
			2,
		},
		{
			"Test rot180",
			"Test",
			rot180,
			4,
			7,
		},
		{
			"CC Team rot270",
			"CC Team",
			rot270,
			3,
			1,
		},
		{
			"Hello World! rot90",
			"Hello World!",
			rot90,
			0,
			8,
		},
		{
			"1234567890 rot270",
			"1234567890",
			rot270,
			9,
			3,
		},
		{
			"CC Team is cool rot180",
			"CC Team is cool",
			rot180,
			4,
			0,
		},
		{
			"The quick brown fox rot90",
			"The quick brown fox",
			rot90,
			5,
			1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Encode
			encoded, err := Encode(tt.text)
			if err != nil {
				t.Fatalf("Encode failed: %v", err)
			}

			// Size of the QR code matrix that contains the input
			// text
			size := v1Size
			if len(tt.text) > maxV1MessageLength {
				size = v2Size
			}

			// Create a simple 32x32 matrix with the QR code at position (0,0)
			// This simulates the decode scenario without rotation
			matrix, err := hexToMatrix(encoded, size)
			if err != nil {
				t.Fatalf("Failed to convert encoded hex to matrix: %v", err)
				return
			}
			paddedMatrix := subMatrixRot(
				padMatrixForDecodeInput(matrix, tt.startRow, tt.startCol),
				0,
				0,
				decodeInputMatrixSize,
				tt.rot,
			)
			hexData := matrixToHex(paddedMatrix)

			// Decode
			decoded, err := Decode(hexData)
			if err != nil {
				t.Fatalf("Decode failed: %v", err)
			}

			if decoded != tt.text {
				t.Errorf(
					"Round trip failed.\nInput:   '%s'\nDecoded: '%s'",
					tt.text,
					decoded,
				)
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
	hexStr := matrixToHex(matrix)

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

func TestSubMatrixRot(t *testing.T) {
	matrix2 := [][]int{
		{1, 2},
		{3, 4},
	}

	matrix4 := [][]int{
		{1, 2, 3, 4},
		{5, 6, 7, 8},
		{9, 10, 11, 12},
		{13, 14, 15, 16},
	}

	tests := []struct {
		name     string
		matrix   [][]int
		startRow int
		startCol int
		size     int
		rot      rotationDirection
		expected [][]int
	}{
		{
			"matrix2 rot90",
			matrix2,
			0,
			0,
			2,
			rot90,
			[][]int{
				{2, 4},
				{1, 3},
			},
		},
		{
			"matrix2 rot180",
			matrix2,
			0,
			0,
			2,
			rot180,
			[][]int{
				{4, 3},
				{2, 1},
			},
		},
		{
			"matrix4 rotation0",
			matrix4,
			0,
			0,
			4,
			rot0,
			matrix4,
		},
		{
			"matrix4 rotation270",
			matrix4,
			0,
			0,
			4,
			rot270,
			[][]int{
				{13, 9, 5, 1},
				{14, 10, 6, 2},
				{15, 11, 7, 3},
				{16, 12, 8, 4},
			},
		},
		{
			"matrix2 rot0 sub1",
			matrix2,
			1,
			0,
			1,
			rot0,
			[][]int{
				{3},
			},
		},
		{
			"matrix2 rot270 sub1",
			matrix2,
			0,
			1,
			1,
			rot270,
			[][]int{
				{2},
			},
		},
		{
			"matrix4 rotation90 sub2",
			matrix4,
			0,
			0,
			2,
			rot90,
			[][]int{
				{2, 6},
				{1, 5},
			},
		},
		{
			"matrix4 rotation180 sub3",
			matrix4,
			1,
			1,
			3,
			rot180,
			[][]int{
				{16, 15, 14},
				{12, 11, 10},
				{8, 7, 6},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := subMatrixRot(tt.matrix, tt.startRow, tt.startCol, tt.size, tt.rot)
			resultHeight := len(result)
			resultWidth := len(result[0])
			expectedHeight := len(tt.expected)
			expectedWidth := len(tt.expected[0])
			if resultHeight != expectedHeight || resultWidth != expectedWidth {
				t.Errorf(
					"wrong sub-matrix size: expected (%d, %d), got (%d, %d)",
					expectedHeight,
					expectedWidth,
					resultHeight,
					resultWidth,
				)
				return
			}

			for row := range expectedHeight {
				for col := range expectedWidth {
					if result[row][col] != tt.expected[row][col] {
						t.Errorf(
							"sub-matrix element mismatch: expected %v, got %v",
							tt.expected,
							result,
						)
						return
					}
				}
			}
		})
	}
}

// padMatrixForDecodeInput is a helper function to create a padded 32x32 hex
// string for testing
//
// NOTICE: the input origMatrix must not be rotated so that this function can
// correctly fill random bits into the zigzag padding area to make the generated
// input decode matrix more realistic
func padMatrixForDecodeInput(origMatrix [][]int, startRow, startCol int) [][]int {
	origSize := len(origMatrix)

	if origSize+startRow > decodeInputMatrixSize || origSize+startCol > decodeInputMatrixSize {
		panic("Cannot embed orig matrix to decode input matrix within boundary")
	}

	paddedMatrix := make([][]int, decodeInputMatrixSize)
	for i := range decodeInputMatrixSize {
		paddedMatrix[i] = make([]int, decodeInputMatrixSize)
	}

	for row := range decodeInputMatrixSize {
		for col := range decodeInputMatrixSize {
			origRow := row - startRow
			origCol := col - startCol
			// Only fill from original matrix if index is in the
			// payload area of the original matrix
			if origRow >= 0 && origRow < origSize && origCol >= 0 && origCol < origSize && !inZigZagPadding(origRow, origCol, origSize) {
				paddedMatrix[row][col] = origMatrix[origRow][origCol]
			} else {
				// Random padding (alternating pattern for simplicity)
				paddedMatrix[row][col] = (row + col) % 2
			}
		}
	}

	return paddedMatrix
}
