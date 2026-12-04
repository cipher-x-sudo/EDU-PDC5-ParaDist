package engine

import (
	"bufio"
	"os"
	"strings"
)

// Wordlist performs hash cracking using a dictionary attack over a specified
// line range in a wordlist file.
//
// This function processes lines [start, end] (inclusive, 0-based) from the
// wordlist file. Each line is treated as a candidate password, hashed, and
// compared against the target hash.
//
// Important assumptions:
//   - The wordlist file must be accessible at the specified path
//   - All workers must have access to the same wordlist file
//   - Line numbers are 0-based (first line is index 0)
//
// The function skips lines before the start index and stops after processing
// the end index. If a match is found, it returns immediately without processing
// remaining lines.
//
// Parameters:
//   - path: file system path to the wordlist file
//   - targetHash: hash value to match against (case-insensitive comparison)
//   - hashType: hash algorithm to use (e.g., "md5", "sha1", "sha256", "ntlm")
//   - start: starting line number (0-based, inclusive)
//   - end: ending line number (0-based, inclusive)
//
// Returns:
//   - found: whether the target hash was successfully cracked
//   - plaintext: the matching word from the wordlist (empty string if not found)
//   - count: number of candidates tested in this chunk
//
// Note: Returns (false, "", 0) if the wordlist file cannot be opened.
func Wordlist(
	path string,
	targetHash string,
	hashType string,
	start, end uint64,
) (found bool, plaintext string, count uint64) {
	// Open wordlist file
	file, err := os.Open(path)
	if err != nil {
		return false, "", 0
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var index uint64

	// Process file line by line
	for scanner.Scan() {
		// Skip lines before the assigned range
		if index < start {
			index++
			continue
		}

		// Stop after processing the assigned range
		if index > end {
			break
		}

		// Extract candidate password (trim whitespace)
		word := strings.TrimSpace(scanner.Text())
		count++

		// Hash and compare (case-insensitive comparison)
		if Hash(word, hashType) == strings.ToLower(targetHash) {
			return true, word, count
		}

		index++
	}

	// Processed entire range without finding a match
	return false, "", count
}
