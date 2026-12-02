package main

import (
	"fmt"
	"go/format"
	"os"
	"sort"
	"strings"
)

func sortedKeys[V any](table map[string]V) []string {
	keys := make([]string, 0, len(table))
	for key := range table {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// writeFormatted writes a generated Go source, as gofmt would.
func writeFormatted(path, source string) error {
	formatted, err := format.Source([]byte(source))
	if err != nil {
		return err
	}
	return os.WriteFile(path, formatted, 0o644)
}

func digestLines(digests []string) string {
	var lines strings.Builder
	for _, digest := range digests {
		fmt.Fprintf(&lines, "\t\t%q,\n", digest)
	}
	return lines.String()
}

// holdsAll is whether every digest is somewhere in the table's text.
func holdsAll(table []byte, digests []string) bool {
	for _, digest := range digests {
		if !strings.Contains(string(table), fmt.Sprintf("%q", digest)) {
			return false
		}
	}
	return true
}
