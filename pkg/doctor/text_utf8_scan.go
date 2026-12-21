package doctor

import "unicode/utf8"

// utf8ChunkBytes is how many bytes of text firstInvalidUTF8 checks at a time, between counting their work.
const utf8ChunkBytes = 32 << 10

// bytesPerTick is how many bytes a pass over text counts as one step of the run's work, as reading does.
const bytesPerTick = readBytesPerCharge

// tickBytes counts the steps a pass over n bytes takes, at least one, and reports whether the run may go on.
func tickBytes(tick func() bool, n int) bool {
	for range max(n/bytesPerTick, 1) {
		if !tick() {
			return false
		}
	}
	return true
}

// firstInvalidUTF8 returns the offset of the first byte of text that does not start a valid UTF-8 sequence, or -1
// when text is valid UTF-8 or tick returned false. It checks text in chunks that end where a character starts, calling
// tick after each, so a long file never keeps the run from its context (review round 1, M7).
func firstInvalidUTF8(text []byte, tick func() bool) int {
	for start := 0; start < len(text); {
		end := utf8ChunkEnd(text, start)
		if !utf8.Valid(text[start:end]) {
			return start + firstInvalidIn(text[start:end])
		}
		if !tickBytes(tick, end-start) {
			return -1
		}
		start = end
	}
	return -1
}

// utf8ChunkEnd returns where the chunk that starts at start ends: utf8ChunkBytes on, moved back to the start of the
// character there, by no more than utf8.UTFMax-1 bytes.
func utf8ChunkEnd(text []byte, start int) int {
	end := min(start+utf8ChunkBytes, len(text))
	for back := 0; end < len(text) && back < utf8.UTFMax-1 && !utf8.RuneStart(text[end]); back++ {
		end--
	}
	return end
}

func firstInvalidIn(chunk []byte) int {
	for offset := 0; offset < len(chunk); {
		r, size := utf8.DecodeRune(chunk[offset:])
		if r == utf8.RuneError && size == 1 {
			return offset
		}
		offset += size
	}
	return len(chunk)
}
