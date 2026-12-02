package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"

	"github.com/lousy-agents/coach/pkg/domain"
)

// npmExtendsScaffolds are the create-vite templates whose tsconfig extends a package that lives in node_modules. They are
// committed as generated, and no row asks them to read complete: each one is the proof of the named cause.
var npmExtendsScaffolds = []npmExtendsScaffold{
	{template: "vue-ts", config: "tsconfig.app.json", specifier: "@vue/tsconfig/tsconfig.dom.json"},
	{template: "svelte-ts", config: "tsconfig.app.json", specifier: "@tsconfig/svelte/tsconfig.json"},
}

type npmExtendsScaffold struct {
	template  string
	config    string
	specifier string
}

func npmExtendsScaffoldEntries() []TableEntry {
	entries := make([]TableEntry, 0, len(npmExtendsScaffolds))
	for _, scaffold := range npmExtendsScaffolds {
		entries = append(entries, Entry(scaffold.template, scaffold))
	}
	return entries
}

func configDiagnosticMessage(diagnostics []domain.Diagnostic, path string) (string, bool) {
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == "ts_config_diagnostic" && strings.TrimSpace(diagnostic.Path) == path {
			return diagnostic.Message, true
		}
	}
	return "", false
}
