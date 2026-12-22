package export

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"time"
)

// FixedEpoch guarantees byte-identical ZIP archives across runs and hosts.
var FixedEpoch = time.Date(1980, time.January, 1, 0, 0, 0, 0, time.UTC)

// BuildDeterministicZIP creates a deterministic ZIP archive with sorted file paths
// and fixed timestamps, returning the ZIP bytes and hex-encoded SHA-256 checksum.
func BuildDeterministicZIP(files map[string][]byte) ([]byte, string, error) {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range names {
		hdr := &zip.FileHeader{
			Name:     name,
			Method:   zip.Deflate,
			Modified: FixedEpoch,
		}
		hdr.SetMode(0o644)
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			_ = zw.Close()
			return nil, "", fmt.Errorf("create zip entry %q: %w", name, err)
		}
		if _, err := w.Write(files[name]); err != nil {
			_ = zw.Close()
			return nil, "", fmt.Errorf("write zip entry %q: %w", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		return nil, "", fmt.Errorf("close zip: %w", err)
	}

	raw := buf.Bytes()
	sum := sha256.Sum256(raw)
	return raw, hex.EncodeToString(sum[:]), nil
}
