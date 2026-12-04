package engine

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"strings"
	"unicode/utf16"

	"golang.org/x/crypto/md4"
)

// Hash computes the hexadecimal digest of the given plaintext using
// the specified hash algorithm.
//
// This function supports multiple hash types commonly used in password
// cracking scenarios. Hash type comparison is case-insensitive.
//
// Supported hash types:
//   - "md5": MD5 hash (128-bit output)
//   - "sha1": SHA-1 hash (160-bit output)
//   - "sha256": SHA-256 hash (256-bit output)
//   - "ntlm": NTLM hash (MD4 of UTF-16LE encoded password)
//
// NTLM implementation details:
//   The NTLM hash algorithm first converts the password to UTF-16LE encoding,
//   then computes the MD4 hash of the resulting bytes. This matches the
//   Windows NTLM authentication protocol.
//
// Parameters:
//   - plain: plaintext password to hash
//   - hashType: hash algorithm name (case-insensitive)
//
// Returns:
//   - string: hexadecimal representation of the hash (lowercase)
//   - empty string: if hashType is unsupported
func Hash(plain, hashType string) string {
	data := []byte(plain)

	switch strings.ToLower(hashType) {
	case "md5":
		sum := md5.Sum(data)
		return hex.EncodeToString(sum[:])

	case "sha1":
		sum := sha1.Sum(data)
		return hex.EncodeToString(sum[:])

	case "sha256":
		sum := sha256.Sum256(data)
		return hex.EncodeToString(sum[:])

	case "ntlm":
		// NTLM hash: MD4(UTF-16LE(password))
		// Convert password to UTF-16LE encoding
		runes := []rune(plain)
		utf16Chars := utf16.Encode(runes)

		// Convert UTF-16 code units to little-endian bytes
		buf := make([]byte, len(utf16Chars)*2)
		for i, c := range utf16Chars {
			binary.LittleEndian.PutUint16(buf[i*2:], c)
		}

		// Compute MD4 hash
		h := md4.New()
		_, _ = h.Write(buf)
		return hex.EncodeToString(h.Sum(nil))
	}

	// Unsupported hash type - return empty string
	return ""
}
