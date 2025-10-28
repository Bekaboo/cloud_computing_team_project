// Package qrcode provides utility functions for qrcode encoding/decoding, etc.
package qrcode

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	// The original QR code has 40 versions with different sizes. In this
	// project, we will only work with modified version 1 and version 2.
	// Version 1 is 21x21 in size, and version 2 is 25x25. Notice in
	// version 1 there is no alignment pattern while version 2 has only one
	// alignment pattern whose center is placed on the coordinate (18,18)
	// where the index starts from 0.
	v1Size = 21
	v2Size = 25

	// Message length limits for each version
	maxV1MessageLength = 13
	maxV2MessageLength = 22

	// You are required to decode a QR code and invoke the authentication
	// server to request an encrypted one-time token.
	// We will send you an encoded hex string in the format from the first
	// part. However, this time the hex string is encoded as a 32x32
	// matrix. The original QR code is hidden in this 32x32 matrix (either
	// version 1 or version 2)
	decodeInputMatrixSize = 32

	positionPatternSize = 8 // 8x8 including separator

	logisticMapInitialX = 0.1
	logisticMapR        = 4.0
	logisticMapMaxValue = 255

	bitsPerByte     = 8
	bitsPerHexChunk = 32

	// Number of bytes used to store payload length
	payloadLengthByteSize = 1

	// Each char is follow by a checksum, so takes 2 bytes in total
	payloadBytesPerChar = 2
)

// Top-left position pattern
var positionPatternTL = [][]int{
	{1, 1, 1, 1, 1, 1, 1, 0},
	{1, 0, 0, 0, 0, 0, 1, 0},
	{1, 0, 1, 1, 1, 0, 1, 0},
	{1, 0, 1, 1, 1, 0, 1, 0},
	{1, 0, 1, 1, 1, 0, 1, 0},
	{1, 0, 0, 0, 0, 0, 1, 0},
	{1, 1, 1, 1, 1, 1, 1, 0},
	{0, 0, 0, 0, 0, 0, 0, 0},
}

var positionPatternTR = subMatrixRot(positionPatternTL, 0, 0, positionPatternSize, rot270) // Top-right position pattern
var positionPatternBL = subMatrixRot(positionPatternTL, 0, 0, positionPatternSize, rot90)  // Bottom-right position pattern

// Skeleton for v1 matrix (21x21)
//   - 0/1: structural pattern + padding to fit zigzag pattern
//   - -1: empty space for payload
var v1Matrix = [][]int{
	{1, 1, 1, 1, 1, 1, 1, 0, 0, -1, -1, -1, -1, 0, 1, 1, 1, 1, 1, 1, 1},
	{1, 0, 0, 0, 0, 0, 1, 0, 0, -1, -1, -1, -1, 0, 1, 0, 0, 0, 0, 0, 1},
	{1, 0, 1, 1, 1, 0, 1, 0, 0, -1, -1, -1, -1, 0, 1, 0, 1, 1, 1, 0, 1},
	{1, 0, 1, 1, 1, 0, 1, 0, 0, -1, -1, -1, -1, 0, 1, 0, 1, 1, 1, 0, 1},
	{1, 0, 1, 1, 1, 0, 1, 0, 0, -1, -1, -1, -1, 0, 1, 0, 1, 1, 1, 0, 1},
	{1, 0, 0, 0, 0, 0, 1, 0, 0, -1, -1, -1, -1, 0, 1, 0, 0, 0, 0, 0, 1},
	{1, 1, 1, 1, 1, 1, 1, 0, 1, 0, 1, 0, 1, 0, 1, 1, 1, 1, 1, 1, 1},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, -1, -1, -1, -1, 0, 0, 0, 0, 0, 0, 0, 0},
	{-1, -1, -1, -1, -1, -1, 1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{-1, -1, -1, -1, -1, -1, 0, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{-1, -1, -1, -1, -1, -1, 1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{-1, -1, -1, -1, -1, -1, 0, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{-1, -1, -1, -1, -1, -1, 1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{1, 1, 1, 1, 1, 1, 1, 0, 0, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{1, 0, 0, 0, 0, 0, 1, 0, 0, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{1, 0, 1, 1, 1, 0, 1, 0, 0, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{1, 0, 1, 1, 1, 0, 1, 0, 0, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{1, 0, 1, 1, 1, 0, 1, 0, 0, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{1, 0, 0, 0, 0, 0, 1, 0, 0, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{1, 1, 1, 1, 1, 1, 1, 0, 0, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
}

var v2Matrix = [][]int{
	{1, 1, 1, 1, 1, 1, 1, 0, 0, -1, -1, -1, -1, -1, -1, -1, -1, 0, 1, 1, 1, 1, 1, 1, 1},
	{1, 0, 0, 0, 0, 0, 1, 0, 0, -1, -1, -1, -1, -1, -1, -1, -1, 0, 1, 0, 0, 0, 0, 0, 1},
	{1, 0, 1, 1, 1, 0, 1, 0, 0, -1, -1, -1, -1, -1, -1, -1, -1, 0, 1, 0, 1, 1, 1, 0, 1},
	{1, 0, 1, 1, 1, 0, 1, 0, 0, -1, -1, -1, -1, -1, -1, -1, -1, 0, 1, 0, 1, 1, 1, 0, 1},
	{1, 0, 1, 1, 1, 0, 1, 0, 0, -1, -1, -1, -1, -1, -1, -1, -1, 0, 1, 0, 1, 1, 1, 0, 1},
	{1, 0, 0, 0, 0, 0, 1, 0, 0, -1, -1, -1, -1, -1, -1, -1, -1, 0, 1, 0, 0, 0, 0, 0, 1},
	{1, 1, 1, 1, 1, 1, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 1, 1, 1, 1, 1, 1},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, -1, -1, -1, -1, -1, -1, -1, -1, 0, 0, 0, 0, 0, 0, 0, 0},
	{-1, -1, -1, -1, -1, -1, 1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{-1, -1, -1, -1, -1, -1, 0, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{-1, -1, -1, -1, -1, -1, 1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{-1, -1, -1, -1, -1, -1, 0, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{-1, -1, -1, -1, -1, -1, 1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{-1, -1, -1, -1, -1, -1, 0, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{-1, -1, -1, -1, -1, -1, 1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{-1, -1, -1, -1, -1, -1, 0, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{-1, -1, -1, -1, -1, -1, 1, -1, -1, -1, -1, -1, -1, -1, -1, 0, 1, 1, 1, 1, 1, -1, -1, -1, -1},
	{0, 0, 0, 0, 0, 0, 0, 0, 0, -1, -1, -1, -1, -1, -1, 0, 1, 0, 0, 0, 1, -1, -1, -1, -1},
	{1, 1, 1, 1, 1, 1, 1, 0, 0, -1, -1, -1, -1, -1, -1, 0, 1, 0, 1, 0, 1, -1, -1, -1, -1},
	{1, 0, 0, 0, 0, 0, 1, 0, 0, -1, -1, -1, -1, -1, -1, 0, 1, 0, 0, 0, 1, -1, -1, -1, -1},
	{1, 0, 1, 1, 1, 0, 1, 0, 0, -1, -1, -1, -1, -1, -1, 0, 1, 1, 1, 1, 1, -1, -1, -1, -1},
	{1, 0, 1, 1, 1, 0, 1, 0, 0, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{1, 0, 1, 1, 1, 0, 1, 0, 0, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{1, 0, 0, 0, 0, 0, 1, 0, 0, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
	{1, 1, 1, 1, 1, 1, 1, 0, 0, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
}

var (
	// Padding pattern: 11101100 00010001 (repeated)
	paddingPattern = []int{1, 1, 1, 0, 1, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1}
	paddingLen     = len(paddingPattern)
)

// Encode encodes a message into a QR code hex string
//  1. Generate payload (data encoding)
//  2. Fill QR code skeleton
//  3. Zigzag fill payload to QR code
//  4. Logistic map
//  5. Convert QR code matrix to hex string
func Encode(message string) (string, error) {
	msgLen := len(message)
	var qrCodeMatrix [][]int

	if msgLen <= maxV1MessageLength {
		qrCodeMatrix = deepCopy(v1Matrix)
	} else if msgLen <= maxV2MessageLength {
		qrCodeMatrix = deepCopy(v2Matrix)
	} else {
		return "", fmt.Errorf(
			"message too long: %d characters (max %d)",
			msgLen,
			maxV2MessageLength,
		)
	}

	fillPayload(qrCodeMatrix, generatePayload(message))
	logisticMap(qrCodeMatrix)

	return matrixToHex(qrCodeMatrix), nil
}

// Decode decodes a QR code hex string to the original message
func Decode(hexData string) (string, error) {
	// Parse hex string to 32x32 matrix
	matrix, err := hexToMatrix(hexData, decodeInputMatrixSize)
	if err != nil {
		return "", fmt.Errorf(
			"failed to convert hex to matrix: %v",
			err,
		)
	}

	qrMatrix, err := findQR(matrix)
	if err != nil {
		return "", fmt.Errorf(
			"failed to find QR code in input matrix: %v",
			err,
		)
	}

	payload := extractPayload(qrMatrix)
	message := decodePayload(payload)

	return message, nil
}

// deepCopy deep-copies double-nested int array from src and return a new
// nested array
func deepCopy(src [][]int) [][]int {
	dst := make([][]int, len(src))
	for i := range src {
		dst[i] = make([]int, len(src[i]))
		copy(dst[i], src[i])
	}
	return dst
}

// generatePayload creates the payload array with length, message, and error correction
func generatePayload(message string) []byte {
	msgLen := len(message)
	payload := []byte{byte(msgLen)}

	for _, rune := range message {
		payload = append(payload, byte(rune))

		// Calculate checksum (XOR of bits)
		checksum := 0
		for b := range bitsPerByte {
			checksum ^= int((rune >> b) & 1)
		}
		payload = append(payload, byte(checksum))
	}

	return payload
}

type zigZagDirection int

const (
	left zigZagDirection = iota
	upRight
	downRight
)

type zigZagMomentumDirection int

const (
	up zigZagMomentumDirection = iota
	down
)

// zigZagCoords returns list of coordinates to traverse the payload of a matrix
// for the given matrix size
func zigZagCoords(size int) [][2]int {
	// Reference standard matrix without payload
	var matrix [][]int
	switch size {
	case v1Size:
		matrix = v1Matrix
	case v2Size:
		matrix = v2Matrix
	default:
		panic(fmt.Sprintf("Error getting zigzag coords: unsupported matrix size: %d", size))
	}

	col := size - 1
	row := size - 1

	dir := left
	momentumDir := up

	coords := make([][2]int, 0)

	for row >= 0 && row < size && col >= 0 && col < size {
		coords = append(coords, [2]int{row, col})

		switch dir {
		case left:
			col--

			// Normal cases, keep filling
			if col >= 0 && matrix[row][col] < 0 {
				switch momentumDir {
				case up:
					dir = upRight
				case down:
					dir = downRight
				default:
					panic(fmt.Sprintf("Invalid zigzag momentum direction: %v", dir))
				}
				continue
			}
			// Handle cases when position is out of boundary or
			// inside reserved area
			//
			// End of filling process
			if col < 0 {
				break
			}
			// Encounter structural patterns, try to move left to
			// cross the timing pattern
			if matrix[row][col-1] >= 0 {
				col--
			}

		case upRight:
			col++
			row--
			dir = left

			// Normal cases
			if col < size && row >= 0 && matrix[row][col] < 0 {
				continue
			}
			// Position outside of boundary, move left instead,
			// following movements will move down
			if col >= size || row < 0 {
				col -= 2
				row++
				momentumDir = down
				continue
			}
			// Position inside reserved area, traverse up until an
			// empty position is found, or move left instead
			origRow := row
			for row >= 0 && matrix[row][col] >= 0 {
				row--
			}
			// Found an empty position within range
			if row >= 0 {
				continue
			}
			// Cannot find an available empty position, move left
			row = origRow + 1
			col = col - 2
			// Special case: inside timing pattern
			if matrix[row][col] >= 0 {
				col--
			}
			momentumDir = down

		case downRight:
			col++
			row++
			dir = left

			// Normal cases
			if col < size && row < size && matrix[row][col] < 0 {
				continue
			}
			// Position outside of boundary, move left instead,
			// following movements will move up
			if col >= size || row >= size {
				col -= 2
				row -= 1
				momentumDir = up
				// Special case: position inside reserved padding column after moving left,
				// in which case we directly move up by position pattern size to skip it
				if matrix[row][col] >= 0 {
					row -= positionPatternSize
				}
				continue
			}
			// Position inside reserved area, traverse down until
			// an empty position is found or move left instead
			origRow := row
			for row < size && matrix[row][col] >= 0 {
				row++
			}
			// Found an empty position within range
			if row < size {
				continue
			}
			// Cannot find an available empty position, move left
			// instead
			row = origRow - 1
			col = col - 2
			momentumDir = up

		default:
			panic(fmt.Sprintf("Invalid zigzag direction: %v", dir))
		}
	}

	return coords
}

// fillPayload fills the payload in zigzag pattern
func fillPayload(matrix [][]int, payload []byte) {
	payloadBits := make([]int, 0)
	for _, b := range payload {
		for bit := bitsPerByte - 1; bit >= 0; bit-- {
			payloadBits = append(payloadBits, int((b>>bit)&1))
		}
	}

	size := len(matrix)
	bitIdx := 0
	paddingIdx := 0

	for _, pos := range zigZagCoords(size) {
		row := pos[0]
		col := pos[1]

		// Fill current bit
		if bitIdx < len(payloadBits) {
			matrix[row][col] = payloadBits[bitIdx]
			bitIdx++
		} else {
			// After you fill all the payload in the image array, but still have some
			// spaces left (assuming you want to encode only one letter, then there should
			// be some extra spaces in the QR image), just keep writing the sequence of
			// 11101100 00010001.
			matrix[row][col] = paddingPattern[paddingIdx%paddingLen]
			paddingIdx++
		}
	}
}

// logisticMap encrypts the matrix using logistic map
func logisticMap(matrix [][]int) {
	size := len(matrix)
	x := logisticMapInitialX
	r := logisticMapR

	logisticSize := size*size/bitsPerByte + 1
	logisticMap := make([]byte, logisticSize)

	for i := range logisticSize {
		logisticMap[i] = byte(math.Floor(x * logisticMapMaxValue))
		x = r * x * (1 - x)
	}

	// Index of QR code pixel
	qrCodePixelIdx := 0
	for row := range size {
		for col := range size {
			logisticMapByteIdx := qrCodePixelIdx / bitsPerByte
			// According to instruction the QR code bits are reversely XORed
			// with logistic map, e.g. the first logistic map number
			// x0 = 25 = b00011001, then:
			// x0 bits:       0   0   0   1   1   0   0   1
			// qr code col: q07 q06 q05 q04 q03 q02 q01 q00
			bitPos := qrCodePixelIdx % bitsPerByte
			mapBit := (logisticMap[logisticMapByteIdx] >> bitPos) & 1
			matrix[row][col] ^= int(mapBit)
			qrCodePixelIdx++
		}
	}
}

// matrixToHex converts matrix to hex string
func matrixToHex(matrix [][]int) string {
	size := len(matrix)
	bits := make([]int, 0, size*size)

	result := []string{}

	for i := range size {
		for j := range size {
			bits = append(bits, matrix[i][j])
		}
	}

	for i := 0; i < len(bits); i += bitsPerHexChunk {
		val := 0
		for j := 0; j < bitsPerHexChunk && i+j < len(bits); j++ {
			val = (val << 1) | bits[i+j]
		}
		result = append(result, fmt.Sprintf("0x%x", val))
	}

	return strings.Join(result, "")
}

// hexToMatrix converts hex string to matrix
func hexToMatrix(hexData string, size int) ([][]int, error) {
	hexData = strings.ReplaceAll(hexData, "0x", " 0x")
	hexData = strings.TrimSpace(hexData)
	hexParts := strings.Split(hexData, " ")

	bits := make([]int, 0)
	for _, part := range hexParts {
		part = strings.TrimPrefix(part, "0x")
		val, err := strconv.ParseUint(part, 16, 64)
		if err != nil {
			return nil, err
		}

		// Determine bit length
		bitLen := bitsPerHexChunk
		if len(bits)+bitsPerHexChunk > size*size {
			bitLen = size*size - len(bits)
		}

		for i := bitLen - 1; i >= 0; i-- {
			bits = append(bits, int((val>>i)&1))
		}
	}

	matrix := make([][]int, size)
	for i := range matrix {
		matrix[i] = make([]int, size)
		for j := range size {
			if i*size+j < len(bits) {
				matrix[i][j] = bits[i*size+j]
			}
		}
	}

	return matrix, nil
}

// findQR locates and extracts QR code from 32x32 matrix
func findQR(matrix [][]int) ([][]int, error) {
	// First decode matrix
	logisticMap(matrix)

	// Brute-force: try both version sizes, all rotations and all positions
	for _, size := range []int{v1Size, v2Size} {
		// Check cases when rotation = 0, 90, 180, 270 degrees
		for _, rotation := range []rotationDirection{rot0, rot90, rot180, rot270} {
			for startRow := 0; startRow <= decodeInputMatrixSize-size; startRow++ {
				for startCol := 0; startCol <= decodeInputMatrixSize-size; startCol++ {
					qr := subMatrixRot(matrix, startRow, startCol, size, rotation)
					if isValidQR(qr) {
						return qr, nil
					}
				}
			}
		}
	}

	return nil, fmt.Errorf("matrix does not contain valid QR code")
}

type rotationDirection int

const (
	rot0 rotationDirection = iota
	rot90
	rot180
	rot270
)

// subMatrixRot extracts a submatrix from given matrix with given rotation
func subMatrixRot(matrix [][]int, startRow, startCol, size int, rot rotationDirection) [][]int {
	subMatrix := make([][]int, size)
	for i := range subMatrix {
		subMatrix[i] = make([]int, size)
	}

	for row := range size {
		for col := range size {
			srcRow := 0
			srcCol := 0
			switch rot {
			case rot0:
				srcRow, srcCol = row, col
			case rot90:
				srcRow, srcCol = col, size-1-row
			case rot180:
				srcRow, srcCol = size-1-row, size-1-col
			case rot270:
				srcRow, srcCol = size-1-col, row
			}
			subMatrix[row][col] = matrix[startRow+srcRow][startCol+srcCol]
		}
	}

	return subMatrix
}

// inZigZagPadding checks if the given position is inside zigzag padding area
//
// Zigzag paddings areas are two small short line to the right of the top-left
// and bottom-right position patterns not used for payload nor structural
// patterns with height = 8 (same as position pattern edge size)
func inZigZagPadding(row, col, size int) bool {
	return col == positionPatternSize &&
		(row >= 0 && row < positionPatternSize || row >= size-positionPatternSize && row < size)
}

// isValidQR checks if matrix contains valid QR structural patterns
//
// Only position pattern is considered, checking timing and alignment patterns
// are not mandatory for a valid QR code
func isValidQR(matrix [][]int) bool {
	size := len(matrix)

	// Check top-left position pattern
	for row := range positionPatternSize {
		for col := range positionPatternSize {
			if matrix[row][col] != positionPatternTL[row][col] {
				return false
			}
		}
	}

	// Check top-right position pattern
	startCol := size - positionPatternSize
	for row := range positionPatternSize {
		for col := startCol; col < size; col++ {
			if matrix[row][col] != positionPatternTR[row][col-startCol] {
				return false
			}
		}
	}

	// Check below-left position pattern
	startRow := size - positionPatternSize
	for row := startRow; row < size; row++ {
		for col := range positionPatternSize {
			if matrix[row][col] != positionPatternBL[row-startRow][col] {
				return false
			}
		}
	}

	return true
}

// extractPayload extracts payload bits from matrix in zigzag pattern
func extractPayload(matrix [][]int) []byte {
	size := len(matrix)
	payload := []byte{}
	payloadLen := 0

	coords := zigZagCoords(size)

	// First get encoded message length
	for bitIdx := range bitsPerByte * payloadLengthByteSize {
		coord := coords[bitIdx]
		row := coord[0]
		col := coord[1]
		// Payload bits are filled from most significant bit to least significant
		// bit, check fillPayload()
		payloadLen = payloadLen<<1 + matrix[row][col]
	}
	payload = append(payload, byte(payloadLen))

	// Then get all meaningful bits in the payload according to the length
	for byteIdx := payloadLengthByteSize; byteIdx < payloadLengthByteSize+payloadLen*payloadBytesPerChar; byteIdx++ {
		var curByte byte
		for bitIdx := range bitsPerByte {
			coord := coords[byteIdx*bitsPerByte+bitIdx]
			row := coord[0]
			col := coord[1]
			curByte = curByte<<1 + byte(matrix[row][col])
		}
		payload = append(payload, curByte)
	}

	return payload
}

// decodePayload decodes payload bytes to message string
func decodePayload(payload []byte) string {
	if len(payload) == 0 {
		return ""
	}

	msgLen := int(payload[0])
	message := make([]byte, 0, msgLen)

	for i := 0; i < msgLen && payloadLengthByteSize+i*payloadBytesPerChar < len(payload); i++ {
		message = append(message, payload[payloadLengthByteSize+i*payloadBytesPerChar])
	}

	return string(message)
}
