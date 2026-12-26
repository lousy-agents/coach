package doctor

import (
	"bytes"
	"strings"
)

// looksLikePath reports whether path, wherever its import stands, is clearly a path: it starts with ./, ../ or ~/, or
// its name ends in an extension Claude Code loads (consensus panel round 22, Q2). So prose such as @reviewer,
// @types/node or @sam.lee is none.
func looksLikePath(path []byte) bool {
	return hasDotPrefix(path) || bytes.HasPrefix(path, []byte("~/")) || hasTextExtension(path)
}

func hasDotPrefix(path []byte) bool {
	return bytes.HasPrefix(path, []byte("./")) || bytes.HasPrefix(path, []byte("../"))
}

// namesFolder reports a path with a slash at its end.
func namesFolder(path []byte) bool { return len(path) > 0 && path[len(path)-1] == '/' }

// withoutMarks returns path without the punctuation at its end that Claude Code does not read as part of it: a sentence's
// marks, and each closing bracket that has no opening one in path. Only a path that then ends in .md is still an import.
func withoutMarks(path []byte) []byte {
	unopened := map[byte]int{}
	for closing, opening := range map[byte]byte{')': '(', ']': '[', '}': '{'} {
		unopened[closing] = bytes.Count(path, []byte{closing}) - bytes.Count(path, []byte{opening})
	}
	for len(path) > 0 {
		last := path[len(path)-1]
		if unopened[last]--; unopened[last] < 0 && bytes.IndexByte([]byte(".,;:!?"), last) < 0 {
			break
		}
		path = path[:len(path)-1]
	}
	return path
}

// textExtensions are the extensions of the files Claude Code loads through an import, in lower case (Claude Code 2.1.358,
// observed on 2026-12-25; docs/doctor/claude-code-imports.md).
var textExtensions = newNameSet(`.md .txt .text .json .yaml .yml .toml .xml .csv .html .htm .css .scss .sass .less .js .ts
	.tsx .jsx .mjs .cjs .mts .cts .py .pyi .pyw .rb .erb .rake .go .rs .java .kt .kts .scala .c .cpp .cc .cxx .h .hpp .hxx
	.cs .swift .sh .bash .zsh .fish .ps1 .bat .cmd .env .ini .cfg .conf .config .properties .sql .graphql .gql .proto .vue
	.svelte .astro .ejs .hbs .pug .jade .php .pl .pm .lua .r .dart .ex .exs .erl .hrl .clj .cljs .cljc .edn .hs .lhs .elm
	.ml .mli .f .f90 .f95 .for .cmake .make .makefile .gradle .sbt .rst .adoc .asciidoc .org .tex .latex .lock .log .diff
	.patch`)

// maxTextExtensionLength is the length of the longest of textExtensions.
const maxTextExtensionLength = len(".properties")

func hasTextExtension(path []byte) bool {
	extension := extensionOf(path)
	return len(extension) <= maxTextExtensionLength && textExtensions[strings.ToLower(string(extension))]
}

// endsInMD reports a path that ends in .md, in any case, a file named only .md among them.
func endsInMD(path []byte) bool {
	return len(path) >= len(".md") && bytes.EqualFold(path[len(path)-len(".md"):], []byte(".md"))
}

// isLoadedByName reports whether Claude Code loads the file that path names, by its name: one with no extension, or with
// one of textExtensions.
func isLoadedByName(path string) bool {
	return len(extensionOf([]byte(path))) == 0 || hasTextExtension([]byte(path))
}

// extensionOf returns the extension of path's last name, its dot included, as Node's path.extname finds it: a name that
// only starts with a dot, such as .env, has none, and one that ends in a dot has that dot.
func extensionOf(path []byte) []byte {
	name := path[bytes.LastIndexByte(path, '/')+1:]
	dot := bytes.LastIndexByte(name, '.')
	if dot <= 0 || string(name) == ".." {
		return nil
	}
	return name[dot:]
}
