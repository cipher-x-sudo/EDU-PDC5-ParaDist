package scheduler

import (
	"bufio"
	"fmt"
	"math"
	"os"

	"dhc/master/storage"
)

// Chunk sizing constants control how work is divided among workers.
//
// These values represent a trade-off between:
//   - Load balancing: smaller chunks allow better distribution
//   - Database overhead: more chunks mean more database rows
//   - Worker efficiency: larger chunks reduce coordination overhead
//
// BruteChunkSize: Number of keyspace indices per brute-force chunk.
//   Each chunk processes this many password candidates before moving to the next.
//
// WordlistChunkSize: Number of wordlist lines per chunk.
//   Each chunk processes this many lines from the wordlist file.
const (
	BruteChunkSize    = 100_000
	WordlistChunkSize = 500_000
)

// GenerateBruteForceChunks splits a brute-force task into fixed-size chunks
// for parallel processing across multiple workers.
//
// This function generates chunks for each password length in the range
// [MinLength, MaxLength]. For each length, the total keyspace size is
// calculated as |charset|^length, which is then divided into chunks of
// approximately BruteChunkSize indices each.
//
// Chunk structure:
//   - Start/End: keyspace index range (inclusive) defining which candidates
//     this chunk covers
//   - Length: password length for all candidates in this chunk
//   - ID: unique identifier following pattern "{taskID}-bf-{length}-{chunkIndex}"
//
// The final chunk for each length is clamped to ensure it doesn't exceed
// the actual keyspace size.
//
// Parameters:
//   - task: task configuration containing charset, length bounds, etc.
//
// Returns:
//   - []*storage.Chunk: slice of chunk objects ready for database insertion
func GenerateBruteForceChunks(task *storage.Task) []*storage.Chunk {
	chunks := []*storage.Chunk{}
	charsetLen := len(task.Charset)

	// Generate chunks for each password length
	// MinLength and MaxLength must be valid for brute-force tasks
	if !task.MinLength.Valid || !task.MaxLength.Valid {
		return []*storage.Chunk{} // Return empty if invalid (shouldn't happen for brute mode)
	}
	
	for length := int(task.MinLength.Int64); length <= int(task.MaxLength.Int64); length++ {
		// Calculate total keyspace size: |charset|^length
		total := math.Pow(float64(charsetLen), float64(length))
		chunkCount := int(math.Ceil(total / float64(BruteChunkSize)))

		// Create chunks for this password length
		for i := 0; i < chunkCount; i++ {
			start := uint64(i * BruteChunkSize)
			end := uint64((i+1)*BruteChunkSize - 1)

			// Clamp final chunk to actual keyspace size
			if float64(end) >= total {
				end = uint64(total) - 1
			}

			chunks = append(chunks, &storage.Chunk{
				ID:     fmt.Sprintf("%s-bf-%d-%d", task.ID, length, i),
				TaskID: task.ID,
				Start:  start,
				End:    end,
				Length: length,
				Status: "pending",
			})
		}
	}

	return chunks
}

// GenerateWordlistChunks splits a wordlist-based task into chunks of
// line-number ranges for parallel processing.
//
// This function reads the wordlist file to count total lines, then divides
// the file into chunks of approximately WordlistChunkSize lines each.
//
// Important design note:
//   The master does NOT store wordlist contents in the database. Instead,
//   it only stores line number ranges. Workers must have access to the
//   same wordlist file at the specified path and process the assigned
//   line ranges independently.
//
// Chunk structure:
//   - Start/End: line number range (0-based, inclusive) defining which
//     lines this chunk covers
//   - Length: number of lines in this chunk
//   - ID: unique identifier following pattern "{taskID}-wl-{chunkIndex}"
//
// Parameters:
//   - task: task configuration containing wordlist file path
//
// Returns:
//   - []*storage.Chunk: slice of chunk objects ready for database insertion
//   - error: file system error if wordlist cannot be opened or read
func GenerateWordlistChunks(task *storage.Task) ([]*storage.Chunk, error) {
	// Open wordlist file for line counting
	file, err := os.Open(task.Wordlist)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Count total lines in the wordlist
	// This is necessary to determine how many chunks to create
	lines := 0
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines++
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Calculate number of chunks needed
	chunkCount := int(math.Ceil(float64(lines) / float64(WordlistChunkSize)))
	chunks := []*storage.Chunk{}

	// Create chunks covering line ranges
	for i := 0; i < chunkCount; i++ {
		start := i * WordlistChunkSize
		end := (i+1)*WordlistChunkSize - 1

		// Clamp final chunk to actual file size
		if end >= lines {
			end = lines - 1
		}

		chunks = append(chunks, &storage.Chunk{
			ID:     fmt.Sprintf("%s-wl-%d", task.ID, i),
			TaskID: task.ID,
			Start:  uint64(start),
			End:    uint64(end),
			Length: end - start + 1,
			Status: "pending",
		})
	}

	return chunks, nil
}
