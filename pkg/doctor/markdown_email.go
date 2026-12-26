package doctor

import "bytes"

// isEmailAddress reports text such as name@example.com.
func isEmailAddress(address []byte) bool {
	name, domain, found := bytes.Cut(address, []byte{'@'})
	if !found || len(name) == 0 {
		return false
	}
	for _, c := range name {
		if !isASCIIAlphanumeric(c) && bytes.IndexByte([]byte(".!#$%&'*+/=?^_`{|}~-"), c) < 0 {
			return false
		}
	}
	for _, label := range bytes.Split(domain, []byte{'.'}) {
		if !isDomainLabel(label) {
			return false
		}
	}
	return true
}

func isDomainLabel(label []byte) bool {
	if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
		return false
	}
	for _, c := range label {
		if !isASCIIAlphanumeric(c) && c != '-' {
			return false
		}
	}
	return true
}
