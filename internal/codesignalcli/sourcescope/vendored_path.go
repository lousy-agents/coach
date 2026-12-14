package sourcescope

import "strings"

// isVendoredPath reports whether a repository-relative path has a vendor or node_modules directory component.
// The segment must match whole, so a directory named vendors or my_vendor is not vendored.
func isVendoredPath(path string) bool {
	segments := strings.Split(path, "/")
	for _, segment := range segments[:len(segments)-1] {
		if segment == "vendor" || segment == "node_modules" {
			return true
		}
	}
	return false
}
