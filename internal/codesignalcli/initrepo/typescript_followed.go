package initrepo

import (
	"io/fs"
	"slices"
	"strconv"
	"strings"
)

// noteFollowed records the packages whose name is written on the import at site, which the model led to a file.
func (b byNameImports) noteFollowed(file, site string) {
	statement := b.statementAt(file, site)
	for name := range b.dirs {
		if quotes(statement, name) {
			b.followed[name] = true
		}
	}
}

// quotes is whether statement holds name, or a subpath of it, as a quoted specifier.
func quotes(statement, name string) bool {
	return slices.ContainsFunc([]string{`'`, `"`, "`"}, func(quote string) bool {
		return strings.Contains(statement, quote+name+quote) || strings.Contains(statement, quote+name+"/")
	})
}

// statementAt is the text from the site's line to the first line that holds a quoted specifier.
func (b byNameImports) statementAt(file, site string) string {
	_, position, _ := strings.Cut(site, ":")
	number, _, _ := strings.Cut(position, ":")
	line, err := strconv.Atoi(number)
	content, readErr := fs.ReadFile(b.snapshot, file)
	if err != nil || readErr != nil || line < 1 {
		return ""
	}
	lines := strings.Split(string(content), "\n")
	for _, text := range lines[min(line-1, len(lines)):] {
		if strings.ContainsAny(text, "'\"`") {
			return text
		}
	}
	return ""
}
