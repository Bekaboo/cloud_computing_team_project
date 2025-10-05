package main

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// TestCase represents a test case with expected result
type TestCase struct {
	Name        string
	Filename    string
	ExpectValid bool
}

// TestResult stores the result of a test execution
type TestResult struct {
	Name   string
	Passed bool
	Got    string
	Error  string
}

func main() {
	// Command line flags
	serverURL := flag.String("server", "http://127.0.0.1:8080", "Server URL to test")
	testDir := flag.String("testdir", "web/blockchain/testdata/cases", "Directory containing test cases")
	verbose := flag.Bool("v", false, "Verbose output")
	flag.Parse()

	fmt.Printf("=== Blockchain Client Tester ===\n")
	fmt.Printf("Server: %s\n", *serverURL)

	// Load test cases
	testCases := getTestCases()
	results := runTests(*serverURL, *testDir, testCases, *verbose)

	// Print summary
	failed := printSummary(results)
	if failed > 0 {
		os.Exit(1)
	}
}

// getTestCases returns all test case definitions
func getTestCases() []TestCase {
	return []TestCase{
		{"00 Valid Baseline", "00_valid_baseline.json", true},
		{"01 Invalid Timestamp Rollback", "01_invalid_timestamp_rollback.json", false},
		{"02 Invalid Missing Signature", "02_invalid_missing_sig.json", false},
		{"03 Invalid Bad Signature", "03_invalid_bad_sig.json", false},
		{"04 Invalid Bad Transaction Hash", "04_invalid_bad_tx_hash.json", false},
		{"05 Invalid Insufficient Balance", "05_invalid_insufficient_balance.json", false},
		{"06 Invalid Duplicate Timestamp", "06_invalid_duplicate_timestamp.json", false},
		{"07 Invalid Block ID Gap", "07_invalid_block_id_gap.json", false},
		{"08 Invalid PoW Target", "08_invalid_pow_target.json", false},
		{"09 Invalid Bad Reward Amount", "09_invalid_bad_reward_amount.json", false},
		{"10 Invalid Miner Transaction Format", "10_invalid_miner_tx_format.json", false},
		{"11 Invalid Empty New Transaction", "11_invalid_empty_new_tx.json", false},
		{"12 Valid Miner Spend Reward+1", "12_valid_miner_spend_reward_plus_one.json", true},
	}
}

func runTests(serverURL string, testDir string, testCases []TestCase, verbose bool) []TestResult {
	results := make([]TestResult, 0, len(testCases))

	for i, tc := range testCases {
		if verbose {
			fmt.Printf("[%d/%d] Testing: %s...\n", i+1, len(testCases), tc.Name)
		}

		result := executeTest(serverURL, testDir, tc, verbose)
		results = append(results, result)

		if result.Passed {
			if verbose {
				fmt.Printf("PASSED\n")
				// output the content of the second line
				if !tc.ExpectValid {
					lines := strings.Split(strings.TrimSpace(result.Got), "\n")
					if len(lines) >= 2 {
						fmt.Printf("- INVALID reason: %s\n", strings.TrimSpace(lines[1]))
					}
				}
				fmt.Printf("\n")
			}
		} else {
			if !verbose {
				fmt.Printf("\nTest failed: %s\n", tc.Name)
			} else {
				fmt.Printf("FAILED\n")
			}
			if result.Error != "" {
				fmt.Printf("- Error:\n%s\n", result.Error)
			}
			fmt.Printf("- Response from server:\n%s\n\n", result.Got)
		}
	}

	return results
}

func executeTest(serverURL, testDir string, tc TestCase, verbose bool) TestResult {
	result := TestResult{
		Name: tc.Name,
	}

	// Step 1: Read JSON file
	filePath := filepath.Join(testDir, tc.Filename)
	jsonData, err := os.ReadFile(filePath)
	if err != nil {
		result.Error = fmt.Sprintf("Failed to read file: %v", err)
		return result
	}

	var minified bytes.Buffer
	err = json.Compact(&minified, jsonData)
	if err != nil {
		result.Error = fmt.Sprintf("Failed to minify JSON: %v", err)
		return result
	}

	// Step 2: Compress with zlib
	var compressed bytes.Buffer
	writer := zlib.NewWriter(&compressed)
	_, err = writer.Write(minified.Bytes())
	if err != nil {
		result.Error = fmt.Sprintf("zlib compress error: %v", err)
		return result
	}
	err = writer.Close()
	if err != nil {
		result.Error = fmt.Sprintf("zlib writer close error: %v", err)
		return result
	}

	// Step 3: Encode with Base64
	encoded := base64.RawURLEncoding.EncodeToString(compressed.Bytes())
	// fmt.Printf("Encoded string %s\n", encoded)
	// Step 4: Send HTTP request
	url := fmt.Sprintf("%s/blockchain?cc=%s", serverURL, encoded)
	resp, err := http.Get(url)
	if err != nil {
		result.Error = fmt.Sprintf("HTTP request failed: %v", err)
		return result
	}
	defer resp.Body.Close()

	// Step 5: Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		result.Error = fmt.Sprintf("Failed to read response: %v", err)
		return result
	}

	responseStr := string(body)
	result.Got = responseStr

	// Step 6: Validate response - check second line
	result.Passed = validateResponse(responseStr, tc.ExpectValid, verbose)

	return result
}

func validateResponse(response string, expectValid bool, verbose bool) bool {
	lines := strings.Split(strings.TrimSpace(response), "\n")

	// Response must have exactly 2 lines
	if len(lines) != 2 {
		if verbose {
			fmt.Printf("Response has %d lines, but expected 2\n", len(lines))
		}
		return false
	}

	secondLine := strings.TrimSpace(lines[1])

	if expectValid {
		// TODO: Implement validation logic
		// This should call external decode() and chainValidate()
		// to validate the blockchain response
		// For now, we only check that it's not INVALID
		isValid := !strings.HasPrefix(secondLine, "INVALID")
		if verbose && isValid {
			fmt.Printf("Response is valid\n")
		}
		return isValid
	} else {
		// For invalid cases: second line should start with "INVALID"
		isInvalid := strings.HasPrefix(secondLine, "INVALID")
		if verbose {
			if isInvalid {
				fmt.Printf("Response is invalid and server returned INVALID\n")
			} else {
				fmt.Printf("Expected INVALID but got: %s\n", secondLine)
			}
		}
		return isInvalid
	}
}

func printSummary(results []TestResult) int {
	fmt.Printf("\n=== Test Summary ===\n")

	passed := 0
	failed := 0

	for _, result := range results {
		if result.Passed {
			passed++
		} else {
			failed++
		}
	}

	total := len(results)

	if total == 0 {
		fmt.Printf("No tests were executed.\n")
		return failed
	}

	fmt.Printf("Total Tests: %d\n", total)
	fmt.Printf("Passed: %d\n", passed)
	fmt.Printf("Failed: %d\n", failed)

	if failed > 0 {
		fmt.Printf("\nFailed Tests:\n")
		for _, result := range results {
			if !result.Passed {
				fmt.Printf("  - %s", result.Name)
				if result.Error != "" {
					fmt.Printf(": %s", result.Error)
				}
				fmt.Printf("\n")
			}
		}
	}

	if passed == total {
		fmt.Printf("\nAll tests passed!\n")
	}
	return failed
}
