package engine

import "dhc/proto/control"

// Execute processes a work chunk using the appropriate cracking strategy.
//
// This is the main entry point for the hash cracking engine. It dispatches
// the chunk to either brute-force or wordlist cracking based on the mode
// specified in the chunk configuration.
//
// The chunk contains all necessary information:
//   - Hash and hash type to match against
//   - Work range (start/end indices)
//   - Mode-specific parameters (charset for brute-force, wordlist path for wordlist)
//
// Parameters:
//   - chunk: chunk configuration received from the master via gRPC
//
// Returns:
//   - found: whether the target hash was successfully cracked
//   - plaintext: the recovered password (empty string if not found)
//   - count: number of candidate passwords tested in this chunk
//
// Note: If an unknown mode is encountered, the function returns (false, "", 0).
// This should never occur if the master properly validates task creation.
func Execute(chunk *control.ChunkResponse) (bool, string, uint64) {
	switch chunk.Mode {
	case "brute":
		return BruteForce(
			chunk.StartIndex,
			chunk.EndIndex,
			chunk.Charset,
			int(chunk.Length),
			chunk.Hash,
			chunk.HashType,
		)

	case "wordlist":
		return Wordlist(
			chunk.Wordlist,
			chunk.Hash,
			chunk.HashType,
			chunk.StartIndex,
			chunk.EndIndex,
		)
	}

	// Unknown mode - return empty result
	// This should never happen if the master validates input correctly
	return false, "", 0
}
