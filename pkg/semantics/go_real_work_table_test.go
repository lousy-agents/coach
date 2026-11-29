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
	for _, call := range tableCalls(table) {
		t.Run(call[0]+"."+call[1], func(t *testing.T) { expectTableCall(t, call[0], call[1]) })
	}
}

// tableCalls flattens the table into (import path, function) pairs.
func tableCalls(table map[string][]string) [][2]string {
	var calls [][2]string
	for importPath, functions := range table {
		for _, function := range functions {
			calls = append(calls, [2]string{importPath, function})
		}
	}
	return calls
}

func expectTableCall(t *testing.T, importPath, function string) {
	t.Helper()
	qualifier := importPath[strings.LastIndex(importPath, "/")+1:]
	source := "package p\n\nimport \"" + importPath + "\"\n\ntype T struct{}\n\nfunc NewT() *T { " + qualifier + "." + function + "(); return &T{} }\n"
	expectTightConstructors(t, source, []string{"NewT"})
}
