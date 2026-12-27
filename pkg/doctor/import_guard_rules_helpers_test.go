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
	"encoding/json": true, "errors": true, "fmt": true, "hash": true, "html": true, "io": true, "io/fs": true, "iter": true,
	"maps": true, "math": true, "math/bits": true, "net/url": true, "path": true, "regexp": true, "slices": true,
	"sort": true, "strconv": true, "strings": true, "sync": true, "unicode": true, "unicode/utf16": true,
	"unicode/utf8": true,
}

// osfsAllowlist is narrower: osfs exists to wrap os.Root and needs nothing else. time is there only to name the zero
// time.Time a FileInfo's ModTime returns in place of the host's.
var osfsAllowlist = map[string]bool{
	"errors": true, "io": true, "io/fs": true, "os": true, "path": true, "strings": true, "time": true,
}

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

// osfsPackageSelectors are the only names osfs may select on each package it imports: opening a root, naming its
// type and reading the host's path separator on os, the string tests that put link text in the library's form, the
// zero time a FileInfo's ModTime returns, the io/fs types and read helpers it applies to the root's FS, and the error kinds it keeps when it replaces
// an error that holds the host path. os.ReadFile, os.Open and the like
// would read the host disk outside the root, so the list is keyed by package, not by name alone (AC-5.7, DR-22).
var osfsPackageSelectors = map[string]map[string]bool{
	"os":      {"OpenRoot": true, "Root": true, "PathSeparator": true},
	"strings": {"HasPrefix": true, "ReplaceAll": true},
	"time":    {"Time": true},
	"errors":  {"New": true, "Is": true},
	"io":      {"EOF": true},
	"io/fs": {
		"FS": true, "File": true, "FileInfo": true, "DirEntry": true, "ReadDirFile": true, "PathError": true,
		"ErrInvalid": true, "ErrNotExist": true, "ErrPermission": true, "ErrExist": true, "ErrClosed": true,
		"ValidPath": true, "ReadFile": true, "ReadDir": true, "Stat": true, "ReadLink": true, "Lstat": true,
	},
}

// osfsValueSelectors are the only names osfs may select on a value: the root's FS and Close, the fs.FS and fs.File
// read methods, a listed entry's Info, and its own fields and methods. Any other name could write, change the disk or expose a host path (an os.Root's
// Name, a file's Fd).
var osfsValueSelectors = map[string]bool{
	"FS": true, "Close": true, "Open": true, "ReadFile": true, "ReadDir": true, "Stat": true, "ReadLink": true,
	"Lstat": true, "Read": true, "root": true, "fsys": true, "windows": true, "opened": true, "f": true, "name": true, "lister": true,
	"Info": true, "DirEntry": true,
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

// yamlParserPackage is the one library package that may import a module outside the standard library, and that module
// (issue #1463).
const yamlParserPackage, yamlParserModule = "internal/yamlblock", "go.yaml.in/yaml/v4"

// yamlParserSelectors are the only names the library may use of the parser: reading a source with the caller's plugin, and
// what a node is. Its other options can name a file to read or let a value come from the environment (yaml.OptsYAML).
var yamlParserSelectors = map[string]bool{
	"NewLoader": true, "WithPlugin": true, "DepthContext": true, "DepthKindFlow": true, "Node": true, "AliasNode": true, "MappingNode": true, "ScalarNode": true, "SequenceNode": true,
	"DoubleQuotedStyle": true, "FlowStyle": true, "FoldedStyle": true, "LiteralStyle": true, "SingleQuotedStyle": true, "TaggedStyle": true,
}

// mayImportModule reports whether the library file rel may import the module path importPath.
func mayImportModule(rel, importPath string) bool {
	return path.Dir(rel) == yamlParserPackage && importPath == yamlParserModule
}

// onlySelectors are the only names that a file outside osfs may select on a package it may import for them alone.
var onlySelectors = map[string]map[string]bool{yamlParserModule: yamlParserSelectors, "time": {"Time": true}}

// overlayPackage makes files of its own, for edits that are not written yet. It imports time to name the zero time.Time that
// their ModTime returns, and makes a *fs.PathError for a path they do not hold, but reads neither from the caller's FS.
const overlayPackage = "internal/overlay"

func mayNameTime(rel, importPath string) bool {
	return path.Dir(rel) == overlayPackage && importPath == "time"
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
