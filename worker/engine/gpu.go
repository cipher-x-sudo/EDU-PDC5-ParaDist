package engine

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	pb "dhc/proto/control"
)

var hashcatModes = map[string]string{
	"md5":    "0",
	"sha1":   "100",
	"sha256": "1400",
	"ntlm":   "1000",
}

// hashcatArgs builds the hashcat command line for a single work chunk.
func hashcatArgs(chunk *pb.ChunkResponse, mode, outFile, potFile string) ([]string, uint64, error) {
	count := chunk.EndIndex - chunk.StartIndex + 1
	if count == 0 {
		return nil, 0, errors.New("empty chunk")
	}

	args := []string{
		"-m", mode,
		"--potfile-path", potFile,
		"--outfile", outFile,
		"--outfile-format", "2",
		"--quiet", "--force", "--restore-disable", "--logfile-disable",
		"--self-test-disable", "--backend-ignore-opencl",
		"--limit", strconv.FormatUint(count, 10),
	}
	if chunk.StartIndex > 0 {
		args = append(args, "--skip", strconv.FormatUint(chunk.StartIndex, 10))
	}

	// shortcut: hashcat mask attack doesn't expose exact per-chunk offsets on GPU;
	// brute chunks stay on CPU, only wordlist chunks use hashcat.
	if chunk.Mode != "wordlist" {
		return nil, 0, fmt.Errorf("GPU engine supports wordlist mode only, got %s", chunk.Mode)
	}
	args = append(args, "-a", "0", chunk.Hash, chunk.Wordlist)

	return args, count, nil
}

// ExecuteGPU cracks a chunk using hashcat on the GPU.
// Returns an error when hashcat cannot run so the caller can fall back to CPU.
func ExecuteGPU(chunk *pb.ChunkResponse) (bool, string, uint64, error) {
	mode, ok := hashcatModes[strings.ToLower(chunk.HashType)]
	if !ok {
		return false, "", 0, fmt.Errorf("unsupported hash type: %s", chunk.HashType)
	}

	dir, err := os.MkdirTemp("", "dhc-gpu-")
	if err != nil {
		return false, "", 0, err
	}
	defer os.RemoveAll(dir)

	outFile := filepath.Join(dir, "out.txt")
	potFile := filepath.Join(dir, "hashcat.pot")
	args, count, err := hashcatArgs(chunk, mode, outFile, potFile)
	if err != nil {
		return false, "", 0, err
	}

	cmd := exec.Command("hashcat", args...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		var exitErr *exec.ExitError
		// Exit code 1 means keyspace exhausted without a match.
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
			return false, "", count, nil
		}
		return false, "", 0, fmt.Errorf("hashcat failed: %v: %s", err, strings.TrimSpace(string(output)))
	}

	data, err := os.ReadFile(outFile)
	if err != nil {
		return false, "", 0, fmt.Errorf("hashcat found a match but outfile is unreadable: %w", err)
	}
	plaintext := strings.SplitN(strings.TrimRight(string(data), "\r\n"), "\n", 2)[0]
	return true, strings.TrimRight(plaintext, "\r"), count, nil
}
