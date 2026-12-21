package doctor

import "bytes"

// isCoreFloat matches [-+]?(\.[0-9]+|[0-9]+(\.[0-9]*)?)([eE][-+]?[0-9]+)?, [-+]?\.(inf|Inf|INF) and
// \.(nan|NaN|NAN).
func isCoreFloat(v []byte) bool {
	switch string(v) {
	case ".nan", ".NaN", ".NAN":
		return true
	}
	unsigned := withoutSign(v)
	switch string(unsigned) {
	case ".inf", ".Inf", ".INF":
		return true
	}
	mantissa, exponent, hasExponent := cutExponent(unsigned)
	if hasExponent && !allBytes(withoutSign(exponent), isDigit) {
		return false
	}
	whole, fraction, hasPoint := cutPoint(mantissa)
	if !hasPoint {
		return allBytes(whole, isDigit)
	}
	return allBytesOrEmpty(whole, isDigit) && allBytesOrEmpty(fraction, isDigit) && (len(whole) > 0 || len(fraction) > 0)
}

// cutExponent and cutPoint look with bytes.IndexByte, which is fast over a value as long as the file, unlike a loop
// (review round 2, R2-M1).
func cutExponent(v []byte) ([]byte, []byte, bool) {
	i := bytes.IndexByte(v, 'e')
	if upper := bytes.IndexByte(v, 'E'); upper >= 0 && (i < 0 || upper < i) {
		i = upper
	}
	if i < 0 {
		return v, nil, false
	}
	return v[:i], v[i+1:], true
}

func cutPoint(v []byte) ([]byte, []byte, bool) {
	return bytes.Cut(v, []byte("."))
}
