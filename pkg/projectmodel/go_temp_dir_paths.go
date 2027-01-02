package projectmodel

import "strings"

// stripTempDir removes the materialized snapshot's absolute temp-dir prefix
// from msg (as embedded by go/packages error text), with the slash that
// follows it, so a file is named by its path in the repository
// ("pkg/service/s.go:4:2", not "/pkg/service/s.go:4:2") and
// CallGraphResult.Coverage.Diagnostics stays deterministic across runs and
// across different absolute snapshot roots -- mirroring relCallSitePath's
// tempDir stripping for call-site paths.
func stripTempDir(msg, tempDir string) string {
	if tempDir == "" {
		return msg
	}
	var stripped strings.Builder
	for {
		at := strings.Index(msg, tempDir)
		if at < 0 {
			break
		}
		end := at + len(tempDir)
		if end < len(msg) && isPathNameByte(msg[end]) {
			stripped.WriteString(msg[:end])
			msg = msg[end:]
			continue
		}
		stripped.WriteString(msg[:at])
		msg = repositoryPathAfterTempDir(msg[end:], strings.Contains(tempDir, `\`))
	}
	stripped.WriteString(msg)
	return stripped.String()
}

// repositoryPathAfterTempDir drops the separator that follows the temporary directory and, when the directory is a Windows
// one, writes the rest of that path (up to the position or the next word) with slashes, as the repository names it.
func repositoryPathAfterTempDir(rest string, windows bool) string {
	separators := "/"
	if windows {
		separators = `/\`
	}
	if rest == "" || !strings.ContainsRune(separators, rune(rest[0])) {
		return rest
	}
	rest = rest[1:]
	if !windows {
		return rest
	}
	end := strings.IndexAny(rest, " :\t\r\n")
	if end < 0 {
		end = len(rest)
	}
	return strings.ReplaceAll(rest[:end], `\`, "/") + rest[end:]
}

// isPathNameByte reports whether b can continue the name of a directory: a message that names
// a sibling whose name starts like the temporary directory's does not name the directory.
func isPathNameByte(b byte) bool {
	return b == '-' || b == '_' || b == '.' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}
