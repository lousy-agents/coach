// Package domain holds what stockroom knows about buckets and their objects.
package domain

import (
	"errors"
	"fmt"
	"path"
	"strings"
	"unicode"
)

const maxKeyBytes = 1024

var (
	ErrBadBucket = errors.New("invalid bucket name")
	ErrBadKey    = errors.New("invalid object key")
)

// Object is one entry of a bucket. Keys use "/" whatever the platform.
type Object struct {
	Key  string
	Size int64
}

// CheckBucket accepts 3 to 63 lower-case letters, digits, dots and dashes,
// starting with a letter or a digit.
func CheckBucket(name string) error {
	if len(name) < 3 || len(name) > 63 {
		return fmt.Errorf("%w %q: want 3 to 63 characters", ErrBadBucket, name)
	}
	if name[0] == '-' || name[0] == '.' {
		return fmt.Errorf("%w %q: starts with %q", ErrBadBucket, name, name[0])
	}
	for _, r := range name {
		if !isBucketRune(r) {
			return fmt.Errorf("%w %q: %q is not allowed", ErrBadBucket, name, r)
		}
	}
	return nil
}

func isBucketRune(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '.'
}

// CheckKey rejects keys that cannot be addressed in a URL path or that would
// break the one-object-per-line output.
func CheckKey(key string) error {
	switch {
	case key == "":
		return fmt.Errorf("%w: empty", ErrBadKey)
	case len(key) > maxKeyBytes:
		return fmt.Errorf("%w: %d bytes, at most %d are allowed", ErrBadKey, len(key), maxKeyBytes)
	case key == "." || key == "..":
		return fmt.Errorf("%w %q", ErrBadKey, key)
	case strings.ContainsFunc(key, unicode.IsControl):
		return fmt.Errorf("%w %q: control character", ErrBadKey, key)
	}
	return nil
}

// Extension returns the lower-case extension of a key without its dot. A name
// such as ".env" has none.
func Extension(key string) string {
	name := strings.TrimLeft(path.Base(key), ".")
	return strings.ToLower(strings.TrimPrefix(path.Ext(name), "."))
}
