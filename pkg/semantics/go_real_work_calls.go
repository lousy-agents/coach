package semantics

import (
	"path"
	"strconv"

	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

// goRealWorkCalls is the closed table of functions that make a Go constructor do real work: they read or change
// state outside the process (the environment, the file system, a database, the network), which is what stops a test
// from building the constructor's type without it. It is keyed by import path, so a call counts only through an
// import of that path, whatever name the file gives it.
var goRealWorkCalls = map[string]map[string]bool{
	"os": functionSet(
		"Getenv", "LookupEnv", "Environ", "Hostname", "Getwd", "UserHomeDir", "UserConfigDir", "UserCacheDir",
		"Open", "OpenFile", "Create", "CreateTemp", "ReadFile", "WriteFile", "ReadDir", "Mkdir", "MkdirAll", "MkdirTemp", "Stat", "Lstat",
	),
	"database/sql": functionSet("Open"),
	"net": functionSet(
		"Dial", "DialTimeout", "DialTCP", "DialUDP", "DialUnix", "DialIP",
		"Listen", "ListenPacket", "ListenTCP", "ListenUDP", "LookupHost", "LookupIP", "LookupAddr",
	),
	"net/http": functionSet("Get", "Head", "Post", "PostForm", "ListenAndServe", "ListenAndServeTLS"),
}

func functionSet(names ...string) map[string]bool {
	set := make(map[string]bool, len(names))
	for _, name := range names {
		set[name] = true
	}
	return set
}

// goRealWorkImportNames maps the name each import of a table package is bound to in this file to the package's path,
// so that `import o "os"` makes `o.Getenv` a table call. A blank or dot import binds no name.
func goRealWorkImportNames(root engine.Node, source []byte) map[string]string {
	binder := &importBinder{source: source, names: map[string]string{}}
	count := root.ChildCount()
	for i := 0; i < count; i++ {
		if child := root.Child(i); child.Kind() == "import_declaration" {
			binder.collect(child)
		}
	}
	return binder.names
}

type importBinder struct {
	source []byte
	names  map[string]string
}

func (b *importBinder) collect(n engine.Node) {
	if n.Kind() == "import_spec" {
		b.bind(n)
		return
	}
	count := n.ChildCount()
	for i := 0; i < count; i++ {
		b.collect(n.Child(i))
	}
}

func (b *importBinder) bind(spec engine.Node) {
	pathNode := spec.ChildByFieldName("path")
	if pathNode == nil {
		return
	}
	importPath, err := strconv.Unquote(pathNode.Utf8Text(b.source))
	if err != nil || goRealWorkCalls[importPath] == nil {
		return
	}
	name := path.Base(importPath)
	if alias := spec.ChildByFieldName("name"); alias != nil {
		name = alias.Utf8Text(b.source)
	}
	if name != "_" && name != "." {
		b.names[name] = importPath
	}
}
