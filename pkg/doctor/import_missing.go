package doctor

import (
	"bytes"
	"strings"
)

// missingMeans is what an import's path says when no file has it (consensus panel rounds 23, Q1, and 24, Q2).
type missingMeans int8

const (
	// meansNothing is a name that reads as something else, such as @types/node, @mock.patch or @me@example.org.
	meansNothing missingMeans = iota
	// meansFile is surely meant as a file, so its import is broken.
	meansFile
	// meansMaybe is a name such as @org/chart.js or @org/config/base.json, which may be a package, a path alias or code. It is meant as a file when
	// the first folder in it is there.
	meansMaybe
	// meansNoText is a path whose extension keeps Claude Code from loading it, whether or not a file has it.
	meansNoText
)

var (
	// documentExtensions are those of textExtensions that documents have.
	documentExtensions = newNameSet(`.md .txt .rst .adoc .asciidoc`)
	// configExtensions are those of configuration files, which packages hold too, as in @tsconfig/strictest/tsconfig.json.
	configExtensions = newNameSet(`.json .yaml .yml .toml`)
	// wordExtensions are those of textExtensions that a domain, a decorator or a call ends in as readily as a file.
	wordExtensions = newNameSet(`.org .patch .text .pl .bash .log .for .make .diff .lock .config`)
)

func meaningOfMissing(path []byte) missingMeans {
	extension := strings.ToLower(string(extensionOf(path)))
	inFolder := bytes.IndexByte(path, '/') >= 0
	switch dotted := hasDotPrefix(path); {
	case holdsOtherSign(path):
		return meansNothing
	case dotted && isLoadedByName(string(path)), documentExtensions[extension], configExtensions[extension] && !inFolder:
		return meansFile
	case dotted:
		return meansNoText
	case !textExtensions[extension], wordExtensions[extension] && !inFolder:
		return meansNothing
	}
	return meansMaybe
}

// holdsOtherSign reports a path with a second @, a colon or a ( that nothing closes, as an address, a handle, a line
// number or a call has.
func holdsOtherSign(path []byte) bool {
	open := 0
	for _, char := range path {
		switch {
		case char == '@', char == ':':
			return true
		case char == '(':
			open++
		case char == ')' && open > 0:
			open--
		}
	}
	return open > 0
}

// isMeantAsFile reports whether token, whose path from dir no file has, is surely meant as one. ok is false when the run
// must stop.
func (w *walker) isMeantAsFile(dir string, token importToken) (meant, ok bool) {
	if token.meaning != meansMaybe {
		return token.meaning == meansFile, true
	}
	folder, _, _ := strings.Cut(cleanedImport(token.name()), "/")
	first, ok := w.resolveImportTarget(dir, folder)
	return first.status == EdgeNotRegular && first.mode.IsDir(), ok
}
