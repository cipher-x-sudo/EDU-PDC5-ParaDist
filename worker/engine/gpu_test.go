package engine

import (
	"strings"
	"testing"

	pb "dhc/proto/control"
)

func TestHashcatArgsWordlist(t *testing.T) {
	chunk := &pb.ChunkResponse{
		Mode:     "wordlist",
		Hash:     "5d41402abc4b2a76b9719d911017c592",
		HashType: "md5",
		Wordlist: "/app/wordlists/rockyou.txt",
		StartIndex: 100,
		EndIndex:   199,
	}
	args, count, err := hashcatArgs(chunk, "0", "out.txt", "pot.txt")
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(args, " ")
	if count != 100 {
		t.Fatalf("count = %d, want 100", count)
	}
	for _, want := range []string{"-m 0", "-a 0", "--skip 100", "--limit 100", "/app/wordlists/rockyou.txt"} {
		if !strings.Contains(joined, want) {
			t.Errorf("args missing %q: %s", want, joined)
		}
	}
}

func TestHashcatArgsRejectsNonWordlist(t *testing.T) {
	chunk := &pb.ChunkResponse{Mode: "brute", HashType: "md5", Charset: "abc", Length: 3, EndIndex: 26}
	if _, _, err := hashcatArgs(chunk, "0", "out.txt", "pot.txt"); err == nil {
		t.Fatal("expected error for brute chunk")
	}
}
