package media

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"regexp"
)

// ErrNotFound is returned when a media blob does not exist.
var ErrNotFound = errors.New("media blob not found")

var digestRe = regexp.MustCompile("^[a-f0-9]{64}$")

// Blob represents a content-addressed media asset.
type Blob struct {
	Digest      string `json:"digest"`
	ContentType string `json:"contentType"`
	SizeBytes   int    `json:"sizeBytes"`
	Data        []byte `json:"-"`
}

// MediaStore defines the content-addressed media storage port (DIP).
type MediaStore interface {
	Put(ctx context.Context, contentType string, data []byte) (Blob, error)
	Get(ctx context.Context, digest string) (Blob, error)
	Delete(ctx context.Context, digest string) error
}

// DigestBytes computes the hex-encoded SHA-256 digest of data.
func DigestBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func validateDigest(digest string) error {
	if !digestRe.MatchString(digest) {
		return errors.New("invalid media digest")
	}
	return nil
}
