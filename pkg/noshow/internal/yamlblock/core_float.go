package yamlblock

import "strings"

// isCoreFloat matches [-+]?(\.[0-9]+|[0-9]+(\.[0-9]*)?)([eE][-+]?[0-9]+)?, [-+]?\.(inf|Inf|INF) and
// \.(nan|NaN|NAN).
func isCoreFloat(v string) bool {
	switch v {
	case ".nan", ".NaN", ".NAN":
		return true
	}
	unsigned := withoutSign(v)
	switch unsigned {
	case ".inf", ".Inf", ".INF":
		return true
	}
	mantissa := unsigned
	if at := strings.IndexAny(unsigned, "eE"); at >= 0 {
		if !allBytes(withoutSign(unsigned[at+1:]), isDigit) {
			return false
		}
		mantissa = unsigned[:at]
	}
	whole, fraction, _ := strings.Cut(mantissa, ".")
	return allBytesOrEmpty(whole, isDigit) && allBytesOrEmpty(fraction, isDigit) && len(whole)+len(fraction) > 0
}
