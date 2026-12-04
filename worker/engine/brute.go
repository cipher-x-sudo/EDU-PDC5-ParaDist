package engine

import "strings"

// indexToString converts a numeric index into a fixed-length password candidate
// by treating the index as a number in base-len(charset).
//
// This function implements the core brute-force keyspace traversal algorithm.
// Each numeric index maps to a unique password candidate of the specified length
// using the provided character set.
//
// Example: With charset "abc" and length 2:
//   - index 0 → "aa"
//   - index 1 → "ab"
//   - index 2 → "ac"
//   - index 3 → "ba"
//   - etc.
//
// Parameters:
//   - index: numeric position in the keyspace (0-based)
//   - charset: character set to use for password generation
//   - length: fixed password length
//
// Returns:
//   - string: password candidate corresponding to the given index
func indexToString(index uint64, charset string, length int) string {
	base := uint64(len(charset))
	result := make([]byte, length)

	// Convert index to base-N representation where N = len(charset)
	// Process from right to left (least significant digit first)
	for i := length - 1; i >= 0; i-- {
		result[i] = charset[index%base]
		index /= base
	}

	return string(result)
}

// BruteForce performs brute-force hash cracking over a specified keyspace range.
//
// This function iterates through numeric indices in the range [start, end] (inclusive),
// generating password candidates of the specified length using the given charset.
// Each candidate is hashed and compared against the target hash.
//
// The algorithm stops early if a match is found, returning the recovered plaintext.
// Otherwise, it exhausts the entire range and returns false.
//
// Parameters:
//   - start: starting keyspace index (inclusive)
//   - end: ending keyspace index (inclusive)
//   - charset: character set for password generation (e.g., "abcdefghijklmnopqrstuvwxyz")
//   - length: fixed password length for all candidates in this range
//   - targetHash: hash value to match against (case-insensitive comparison)
//   - hashType: hash algorithm to use (e.g., "md5", "sha1", "sha256", "ntlm")
//
// Returns:
//   - found: whether the target hash was successfully cracked
//   - plaintext: the recovered password (empty string if not found)
//   - count: number of candidates tested (always end - start + 1 if not found)
func BruteForce(start, end uint64, charset string, length int, targetHash, hashType string) (bool, string, uint64) {
	var count uint64

	// Iterate through the assigned keyspace range
	for i := start; i <= end; i++ {
		// Generate password candidate from numeric index
		plain := indexToString(i, charset, length)
		count++

		// Hash and compare (case-insensitive comparison)
		if Hash(plain, hashType) == strings.ToLower(targetHash) {
			return true, plain, count
		}
	}

	// Exhausted range without finding a match
	return false, "", count
}
