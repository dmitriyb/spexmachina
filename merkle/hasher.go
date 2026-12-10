package merkle

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"sort"
)

// HashFile computes the SHA-256 hash of a file by streaming its contents.
// Returns the hex-encoded hash string.
func HashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("merkle: hash %s: %w", path, err)
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("merkle: hash %s: %w", path, err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// HashFileFS computes the SHA-256 hash of a file read through fsys — the
// in-memory-tree counterpart of HashFile, used when the tree being hashed is
// not (or not yet) on disk.
func HashFileFS(fsys fs.FS, name string) (string, error) {
	f, err := fsys.Open(name)
	if err != nil {
		return "", fmt.Errorf("merkle: hash %s: %w", name, err)
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("merkle: hash %s: %w", name, err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// HashBytes computes the SHA-256 hash of a byte slice.
// Returns the hex-encoded hash string.
func HashBytes(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// HashChildren computes a deterministic SHA-256 hash for an interior node
// by sorting child hashes lexicographically before concatenation.
// Inputs must be fixed-length hex hash strings (e.g. from HashFile).
func HashChildren(childHashes []string) string {
	sorted := make([]string, len(childHashes))
	copy(sorted, childHashes)
	sort.Strings(sorted)
	h := sha256.New()
	for _, ch := range sorted {
		h.Write([]byte(ch))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// HashComposedLeaf computes a leaf's composed hash: one SHA-256 digest over
// the leaf's own bytes followed by the hashes of the units it carries, sorted
// ascending and deduplicated, joined with no separator. The order and any
// repetition of the units are already in the leaf's own bytes, so they are
// normalised away. With no units the result is HashBytes(ownBytes), the plain
// leaf hash. Composition is depth one: unitHashes are the carried units' own
// leaf hashes, never folded with the units their text links.
func HashComposedLeaf(ownBytes []byte, unitHashes []string) string {
	units := make([]string, len(unitHashes))
	copy(units, unitHashes)
	sort.Strings(units)
	h := sha256.New()
	h.Write(ownBytes)
	for i, u := range units {
		if i > 0 && u == units[i-1] {
			continue
		}
		h.Write([]byte(u))
	}
	return hex.EncodeToString(h.Sum(nil))
}
