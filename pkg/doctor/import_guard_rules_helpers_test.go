package doctor_test

import (
	"path"
	"strings"
)

const (
	libraryImportPath = "github.com/lousy-agents/coach/pkg/doctor"
	osfsImportPath    = libraryImportPath + "/osfs"
)

// libraryAllowlist is every standard-library package the library may import. A package that reaches the machine
// (os, net, syscall, time, runtime, mime, hash/maphash, reflect, unsafe, cgo) is left off, so a new import is
// refused until someone decides it keeps the library pure (DR-1, DR-3). embed is allowed because it reads only bytes
// compiled into the binary, never the disk the program runs on.
var libraryAllowlist = map[string]bool{
	"bufio": true, "bytes": true, "cmp": true, "context": true, "crypto/sha256": true, "embed": true, "encoding/hex": true,
	"encoding/json": true, "errors": true, "fmt": true, "hash": true, "io": true, "io/fs": true, "iter": true,
	"maps": true, "math": true, "math/bits": true, "net/url": true, "path": true, "regexp": true, "slices": true,
	"sort": true, "strconv": true, "strings": true, "sync": true, "unicode": true, "unicode/utf16": true,
	"unicode/utf8": true,
}

// osfsAllowlist is narrower: osfs exists to wrap os.Root and needs nothing else.
var osfsAllowlist = map[string]bool{"errors": true, "io": true, "io/fs": true, "os": true, "path": true, "strings": true}

// bannedSelectors are uses no package may make: printing (AC-1.6), a clock of the library's own (DR-13), and the
// process's standard streams.
var bannedSelectors = map[string]map[string]bool{
	"fmt": {
		"Print": true, "Printf": true, "Println": true, "Fprint": true, "Fprintf": true, "Fprintln": true,
		"Scan": true, "Scanf": true, "Scanln": true,
	},
	"context": {"WithTimeout": true, "WithTimeoutCause": true, "WithDeadline": true, "WithDeadlineCause": true},
	"os":      {"Stdout": true, "Stderr": true, "Stdin": true},
}

var outputBuiltins = map[string]bool{"print": true, "println": true}

// osfsPackageSelectors are the only names osfs may select on each package it imports: opening a root and naming its
// type on os, and the io/fs types and read helpers it applies to the root's FS. os.ReadFile, os.Open and the like
// would read the host disk outside the root, so the list is keyed by package, not by name alone (AC-5.7, DR-22).
var osfsPackageSelectors = map[string]map[string]bool{
	"os": {"OpenRoot": true, "Root": true},
	"io/fs": {
		"FS": true, "File": true, "FileInfo": true, "DirEntry": true, "PathError": true, "ErrInvalid": true,
		"ValidPath": true, "ReadFile": true, "ReadDir": true, "Stat": true, "ReadLink": true, "Lstat": true,
	},
}

// osfsValueSelectors are the only names osfs may select on a value: the root's FS and Close, the fs.FS read methods,
// and its own fields and methods. Any other name could write, change the disk or expose a host path (an os.Root's
// Name, a file's Fd).
var osfsValueSelectors = map[string]bool{
	"FS": true, "Close": true, "Open": true, "ReadFile": true, "ReadDir": true, "Stat": true, "ReadLink": true,
	"Lstat": true, "root": true, "fsys": true, "opened": true,
}

func osfsMaySelect(pkg, name string) bool {
	if pkg == "" {
		return osfsValueSelectors[name]
	}
	return osfsPackageSelectors[pkg][name]
}

func isStandardLibrary(importPath string) bool {
	first, _, _ := strings.Cut(importPath, "/")
	return !strings.Contains(first, ".")
}

func isOSFSPackage(importPath string) bool {
	return importPath == osfsImportPath || strings.HasPrefix(importPath, osfsImportPath+"/")
}

// inOSFSPackage reports whether rel is a file of the osfs package itself; a package below it gets the library's
// rules.
func inOSFSPackage(rel string) bool {
	return path.Dir(rel) == "osfs"
}

// isUnscannedLibraryPackage reports whether importPath is a library package under a directory the go tool skips in
// ./... and the guard never scans (testdata, or a name starting with _ or .), which an explicit import still builds.
func isUnscannedLibraryPackage(importPath string) bool {
	rest, found := strings.CutPrefix(importPath, libraryImportPath+"/")
	if !found {
		return false
	}
	for _, segment := range strings.Split(rest, "/") {
		if segment == "testdata" || strings.HasPrefix(segment, "_") || strings.HasPrefix(segment, ".") {
			return true
		}
	}
	return false
}

func isLibraryPackage(importPath string) bool {
	return importPath == libraryImportPath || strings.HasPrefix(importPath, libraryImportPath+"/")
}

func allowlistFor(inOSFS bool) map[string]bool {
	if inOSFS {
		return osfsAllowlist
	}
	return libraryAllowlist
}
