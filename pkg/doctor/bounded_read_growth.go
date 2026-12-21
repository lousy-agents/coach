package doctor

import "io/fs"

// statedReadBytes is how many bytes the file's Stat says a read of it takes, its size and one more to see its end, at
// most most; 0 when Stat gives no size. It only steers how the buffer grows, never how much is allocated before the
// file delivers bytes, since an FS can claim any size: archive/zip's gives whatever an entry's header declares
// (review round 5, R5-M1).
func statedReadBytes(file fs.File, most int64) int64 {
	info, err := file.Stat()
	switch {
	case err != nil || info.Size() <= 0:
		return 0
	case info.Size() >= most:
		return most
	}
	return info.Size() + 1
}

// statTrustBytes is the largest buffer a read allocates on the word of the file's Stat alone, before the file has
// delivered a byte, less the one byte that sees its end: most agent files are smaller and are read into a buffer of
// just their size, and a thousand files whose Stat over-reports cost at most this much each (review round 5, R5-M1).
const statTrustBytes = 64 << 10

// statedGrowth is how many times over a full buffer grows while the stated size is larger: fast toward a size that is
// honest, yet never more than this many times what the file has delivered, whatever it claims.
const statedGrowth = 8

// growth is how many bytes a full buffer grows by: toward the stated size, at most statedGrowth times over, while the
// file has delivered less than it states, and by doubling once it has delivered that much, never past max. A step that
// would stop one byte short of the stated size takes that byte too, so a file of exactly statTrustBytes times a power
// of statedGrowth is not copied once more only to read its end (review round 6, R6-L1 and R6-L2).
func (r *boundedRead) growth() int64 {
	held := int64(len(r.content))
	if r.stated <= held {
		return min(held, r.max-held)
	}
	target := min(r.stated, statedGrowth*held)
	if r.stated-target == 1 {
		target = r.stated
	}
	return target - held
}

// grownBy copies content into a buffer with exactly n more bytes of room; slices.Grow may round the room up, and does
// so differently under the race detector.
func grownBy(content []byte, n int64) []byte {
	grown := make([]byte, len(content), int64(len(content))+n)
	copy(grown, content)
	return grown
}
