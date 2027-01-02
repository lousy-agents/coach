package initrepo

import (
	"io/fs"
	"slices"
	"strconv"
	"strings"
)

// reaches is whether some import of the package's subpath, as its exports write it, was led to a file.
func (b byNameImports) reaches(name string) func(subpath string) bool {
	return func(subpath string) bool {
		specifier := name + strings.TrimPrefix(subpath, ".")
		return slices.ContainsFunc(b.reached, func(statement string) bool { return quotes(statement, specifier) })
	}
}

// quotes is whether statement holds specifier, whole, as a quoted string.
func quotes(statement, specifier string) bool {
	return slices.ContainsFunc([]string{`'`, `"`, "`"}, func(quote string) bool {
		return strings.Contains(statement, quote+specifier+quote)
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
