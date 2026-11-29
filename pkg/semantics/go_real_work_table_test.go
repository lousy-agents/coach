package semantics

import (
	"strings"
	"testing"
)

// The table of #876's ruling, written out here and not read from the code, so that a function dropped from it, or
// listed under another package, fails a row.
func TestGoTightConstructors_EveryFunctionOfTheTableIsARealWorkCall(t *testing.T) {
	table := map[string][]string{
		"os": {
			"Getenv", "LookupEnv", "Environ", "Hostname", "Getwd", "UserHomeDir", "UserConfigDir", "UserCacheDir",
			"Open", "OpenFile", "Create", "CreateTemp", "ReadFile", "WriteFile", "ReadDir", "Mkdir", "MkdirAll", "MkdirTemp", "Stat", "Lstat",
		},
		"database/sql": {"Open"},
		"net": {
			"Dial", "DialTimeout", "DialTCP", "DialUDP", "DialUnix", "DialIP",
			"Listen", "ListenPacket", "ListenTCP", "ListenUDP", "LookupHost", "LookupIP", "LookupAddr",
		},
		"net/http": {"Get", "Head", "Post", "PostForm", "ListenAndServe", "ListenAndServeTLS"},
	}
	for importPath, functions := range table {
		for _, function := range functions {
			t.Run(importPath+"."+function, func(t *testing.T) { expectTableCall(t, importPath, function) })
		}
	}
}

func expectTableCall(t *testing.T, importPath, function string) {
	t.Helper()
	qualifier := importPath[strings.LastIndex(importPath, "/")+1:]
	source := "package p\n\nimport \"" + importPath + "\"\n\ntype T struct{}\n\nfunc NewT() *T { " + qualifier + "." + function + "(); return &T{} }\n"
	expectTightConstructors(t, source, []string{"NewT"})
}
