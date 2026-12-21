package doctor

// byteSet is a set of bytes, one bit each.
type byteSet [4]uint64

func (s *byteSet) add(c byte) { s[c/64] |= 1 << (c % 64) }

func (s byteSet) has(c byte) bool { return s[c/64]&(1<<(c%64)) != 0 }

// addRange adds every byte from lo to hi, none when hi is below lo, a word at a time.
func (s *byteSet) addRange(lo, hi byte) {
	for word := int(lo) / 64; word <= int(hi)/64 && lo <= hi; word++ {
		from, to := max(int(lo), word*64), min(int(hi), word*64+63)
		s[word] |= (^uint64(0) >> (63 - (to - from))) << (from - word*64)
	}
}

func (s byteSet) union(other byteSet) byteSet {
	for i := range s {
		s[i] |= other[i]
	}
	return s
}

func (s byteSet) complement() byteSet {
	for i := range s {
		s[i] = ^s[i]
	}
	return s
}
