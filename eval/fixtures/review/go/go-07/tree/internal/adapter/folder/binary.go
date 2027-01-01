package folder

import "bytes"

// looksBinary reports whether data is something else than text.
func looksBinary(data []byte) bool {
	return bytes.IndexByte(data, 0) >= 0
}
