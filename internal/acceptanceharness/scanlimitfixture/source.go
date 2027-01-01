package main

import (
	"fmt"
	"strings"
)

// source is one file of pkg, about size bytes long.
func source(pkg goPackage, file, size int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "package %s\n\nimport (\n\t\"context\"\n\t\"errors\"\n\t\"fmt\"\n\t\"strings\"\n", pkg.name())
	if pkg.layer == "handlers" {
		b.WriteString("\t\"net/http\"\n")
	}
	for i, imported := range pkg.imports {
		fmt.Fprintf(&b, "\tdep%d %q\n", i, imported.importPath())
	}
	b.WriteString(")\n")
	fmt.Fprintf(&b, recordType, file, file, file, file)
	if pkg.layer == "handlers" {
		fmt.Fprintf(&b, handler, file, file, file, file)
	}
	for n := 0; n == 0 || b.Len()+functionBytes <= size; n++ {
		fmt.Fprintf(&b, "\n// Run%d_%d normalises its input and passes it on.\nfunc Run%d_%d(ctx context.Context, in string) (string, error) {\n", file, n, file, n)
		b.WriteString(body)
		if len(pkg.imports) > 0 {
			i := n % len(pkg.imports)
			fmt.Fprintf(&b, "\tif out, err := dep%d.Run0_0(ctx, trimmed); err == nil {\n\t\ttrimmed = out\n\t}\n", i)
		}
		b.WriteString("\treturn fmt.Sprintf(\"%s/%d\", trimmed, len(parts)), nil\n}\n")
		if n < len(pkg.imports) {
			fmt.Fprintf(&b, "\nvar _%d_%d = dep%d.Run0_0\n", file, n, n)
		}
	}
	pad(&b, size)
	return b.String()
}

// pad fills what the functions left of size with comment lines.
func pad(b *strings.Builder, size int) {
	for left := size - b.Len(); left > len("//\n"); left = size - b.Len() {
		b.WriteString("//" + strings.Repeat("-", min(left, 80)-len("//\n")) + "\n")
	}
}

const functionBytes = 600

const recordType = `
// Record%d is a stored value.
type Record%d struct {
	ID    string
	Tags  []string
	Count int
}

// Valid reports whether the record can be saved.
func (r *Record%d) Valid() bool { return r != nil && r.ID != "" && r.Count >= 0 }

var errEmpty%d = errors.New("empty input")
`

const handler = `
// Serve%d answers one request.
func Serve%d(w http.ResponseWriter, r *http.Request) {
	out, err := Run%d_0(r.Context(), r.URL.Path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	_, _ = fmt.Fprint(w, out)
}

func init() { http.HandleFunc("/%d", func(w http.ResponseWriter, r *http.Request) {}) }
`

const body = `	if err := ctx.Err(); err != nil {
		return "", err
	}
	trimmed := strings.TrimSpace(in)
	if trimmed == "" {
		return "", errors.New("empty input")
	}
	parts := strings.Split(trimmed, ",")
	for i, part := range parts {
		switch {
		case len(part) > 64:
			parts[i] = part[:64]
		case strings.HasPrefix(part, "#"):
			parts[i] = strings.ToUpper(part)
		}
	}
`
