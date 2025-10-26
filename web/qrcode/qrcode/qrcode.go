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
	version1Size = 21
	version2Size = 25
)

// Encode encodes a message into a QR code hex string
func Encode(message string) (string, error) {
	msgLen := len(message)
	var size int

	if msgLen <= 13 {
		size = version1Size
	} else if msgLen <= 22 {
		size = version2Size
	} else {
		return "", fmt.Errorf("message too long: %d characters", msgLen)
	}

	qrCodeMatrix := make([][]int, size)
	for i := range qrCodeMatrix {
		qrCodeMatrix[i] = make([]int, size)
	}

	fillStructuralPatterns(qrCodeMatrix, size)
	payload := generatePayload(message)
	fillPayload(qrCodeMatrix, payload, size)
	applyLogisticMap(qrCodeMatrix, size)

	return matrixToHex(qrCodeMatrix, size), nil
}

// Decode decodes a QR code hex string to the original message
func Decode(hexData string) (string, error) {
	// Parse hex string to 32x32 matrix
	matrix, err := hexToMatrix(hexData, 32)
	if err != nil {
		return "", err
	}

	qrMatrix, size, err := findQRCode(matrix)
	if err != nil {
		return "", err
	}

	reverseLogisticMap(qrMatrix, size)
	payload := extractPayload(qrMatrix, size)
	message := decodePayload(payload)

	return message, nil
}

// fillStructuralPatterns fills position detection, timing, and alignment patterns
func fillStructuralPatterns(matrix [][]int, size int) {
	// Position detection patterns (8x8 blocks at three corners)
	fillPositionPattern(matrix, 0, 0)
	fillPositionPattern(matrix, 0, size-8)
	fillPositionPattern(matrix, size-8, 0)

	// Timing patterns (row 6 and column 6)
	for i := 8; i < size-8; i++ {
		matrix[6][i] = i % 2
		matrix[i][6] = i % 2
	}

	// Alignment pattern for version 2
	if size == version2Size {
		fillAlignmentPattern(matrix, 18, 18)
	}
}

// fillPositionPattern fills a 7x7 position detection pattern with 8x8 separator
func fillPositionPattern(matrix [][]int, row, col int) {
	// 8x8 white border (separator)
	for i := range 8 {
		for j := range 8 {
			matrix[row+i][col+j] = 0
		}
	}

	// 7x7 black outer border
	for i := range 7 {
		matrix[row+i][col] = 1
		matrix[row+i][col+6] = 1
		matrix[row][col+i] = 1
		matrix[row+6][col+i] = 1
	}

	// 3x3 black center
	for i := 2; i < 5; i++ {
		for j := 2; j < 5; j++ {
			matrix[row+i][col+j] = 1
		}
	}
}

// fillAlignmentPattern fills a 5x5 alignment pattern
func fillAlignmentPattern(matrix [][]int, centerRow, centerCol int) {
	for i := -2; i <= 2; i++ {
		for j := -2; j <= 2; j++ {
			if i == 0 && j == 0 {
				matrix[centerRow+i][centerCol+j] = 1
			} else if i == -2 || i == 2 || j == -2 || j == 2 {
				matrix[centerRow+i][centerCol+j] = 1
			} else {
				matrix[centerRow+i][centerCol+j] = 0
			}
		}
	}
}

// generatePayload creates the payload array with length, message, and error correction
func generatePayload(message string) []byte {
	msgLen := len(message)
	payload := []byte{byte(msgLen)}

	for i := range msgLen {
		char := message[i]
		payload = append(payload, char)

		// Calculate checksum (XOR of bits)
		checksum := 0
		for b := range 8 {
			checksum ^= int((char >> b) & 1)
		}
		payload = append(payload, byte(checksum))
	}

	return payload
}

// fillPayload fills the payload in zigzag pattern
func fillPayload(matrix [][]int, payload []byte, size int) {
	payloadBits := make([]int, 0)
	for _, b := range payload {
		for bit := 7; bit >= 0; bit-- {
			payloadBits = append(payloadBits, int((b>>bit)&1))
		}
	}

	// Padding pattern
	paddingPattern := []int{1, 1, 1, 0, 1, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 1}

	bitIdx := 0
	col := size - 1
	goingUp := true

	for col >= 0 {
		if col == 6 {
			col--
		}
		if col < 0 {
			break
		}

		for dc := range 2 {
			c := col - dc

			for r := range size {
				var row int
				if goingUp {
					row = size - 1 - r
				} else {
					row = r
				}

				if !isReserved(row, c, size) {
					if bitIdx < len(payloadBits) {
						matrix[row][c] = payloadBits[bitIdx]
					} else {
						matrix[row][c] = paddingPattern[(bitIdx-len(payloadBits))%16]
					}
					bitIdx++
				}
			}
		}

		col -= 2
		goingUp = !goingUp
	}

}

// isReserved checks if a position is reserved for structural patterns
func isReserved(row, col, size int) bool {
	// Position detection patterns (8x8)
	if (row < 8 && col < 8) || (row < 8 && col >= size-8) || (row >= size-8 && col < 8) {
		return true
	}

	// Timing patterns
	if row == 6 || col == 6 {
		return true
	}

	// Alignment pattern for version 2
	if size == version2Size && row >= 16 && row <= 20 && col >= 16 && col <= 20 {
		return true
	}

	return false
}

// applyLogisticMap encrypts the matrix using logistic map
func applyLogisticMap(matrix [][]int, size int) {
	x := 0.1
	r := 4.0

	logisticSize := size*size/8 + 1
	logisticMap := make([]int, logisticSize)

	for i := range logisticSize {
		logisticMap[i] = int(math.Floor(x * 255))
		x = r * x * (1 - x)
	}

	bitIdx := 0
	for i := range size {
		for j := range size {
			mapIdx := bitIdx / 8
			bitPos := 7 - (bitIdx % 8)

			if mapIdx < len(logisticMap) {
				mapBit := (logisticMap[mapIdx] >> bitPos) & 1
				matrix[i][j] ^= mapBit
			}
			bitIdx++
		}
	}
}

// reverseLogisticMap decrypts the matrix
func reverseLogisticMap(matrix [][]int, size int) {
	applyLogisticMap(matrix, size) // XOR is its own inverse
}

// matrixToHex converts matrix to hex string
func matrixToHex(matrix [][]int, size int) string {
	var result []string
	bits := make([]int, 0)

	for i := range size {
		for j := range size {
			bits = append(bits, matrix[i][j])
		}
	}

	for i := 0; i < len(bits); i += 32 {
		val := 0
		for j := 0; j < 32 && i+j < len(bits); j++ {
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
		bitLen := 32
		if len(bits)+32 > size*size {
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

// findQRCode locates and extracts QR code from 32x32 matrix
func findQRCode(matrix [][]int) ([][]int, int, error) {
	// Try both version sizes and all rotations
	for _, size := range []int{version1Size, version2Size} {
		for rotation := range 4 {
			for startRow := 0; startRow <= 32-size; startRow++ {
				for startCol := 0; startCol <= 32-size; startCol++ {
					qr := extractAndRotate(matrix, startRow, startCol, size, rotation)
					if isValidQR(qr, size) {
						return qr, size, nil
					}
				}
			}
		}
	}

	return nil, 0, fmt.Errorf("QR code not found in matrix")
}

// extractAndRotate extracts a submatrix and rotates it
func extractAndRotate(matrix [][]int, startRow, startCol, size, rotation int) [][]int {
	result := make([][]int, size)
	for i := range result {
		result[i] = make([]int, size)
	}

	for i := range size {
		for j := range size {
			var srcI, srcJ int
			switch rotation {
			case 0:
				srcI, srcJ = i, j
			case 1: // 90 degrees
				srcI, srcJ = j, size-1-i
			case 2: // 180 degrees
				srcI, srcJ = size-1-i, size-1-j
			case 3: // 270 degrees
				srcI, srcJ = size-1-j, i
			}
			result[i][j] = matrix[startRow+srcI][startCol+srcJ]
		}
	}

	return result
}

// isValidQR checks if matrix contains valid QR structural patterns
func isValidQR(matrix [][]int, size int) bool {
	// Check position patterns
	if !checkPositionPattern(matrix, 0, 0) {
		return false
	}
	if !checkPositionPattern(matrix, 0, size-8) {
		return false
	}
	if !checkPositionPattern(matrix, size-8, 0) {
		return false
	}

	return true
}

// checkPositionPattern verifies position detection pattern
func checkPositionPattern(matrix [][]int, row, col int) bool {
	// Check 7x7 outer border is black
	for i := range 7 {
		if matrix[row+i][col] != 1 || matrix[row+i][col+6] != 1 {
			return false
		}
		if matrix[row][col+i] != 1 || matrix[row+6][col+i] != 1 {
			return false
		}
	}

	// Check 3x3 center is black
	for i := 2; i < 5; i++ {
		for j := 2; j < 5; j++ {
			if matrix[row+i][col+j] != 1 {
				return false
			}
		}
	}

	return true
}

// extractPayload extracts payload bits from matrix in zigzag pattern
func extractPayload(matrix [][]int, size int) []byte {
	bits := make([]int, 0)

	col := size - 1
	goingUp := true

	for col >= 0 {
		if col == 6 {
			col--
		}
		if col < 0 {
			break
		}

		for dc := range 2 {
			c := col - dc

			for r := range size {
				var row int
				if goingUp {
					row = size - 1 - r
				} else {
					row = r
				}

				if !isReserved(row, c, size) {
					bits = append(bits, matrix[row][c])
				}
			}
		}

		col -= 2
		goingUp = !goingUp
	}

	payload := make([]byte, len(bits)/8)
	for i := range payload {
		val := 0
		for j := range 8 {
			val = (val << 1) | bits[i*8+j]
		}
		payload[i] = byte(val)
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

	for i := 0; i < msgLen && 1+i*2 < len(payload); i++ {
		message = append(message, payload[1+i*2])
	}

	return string(message)
}
