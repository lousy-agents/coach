package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/domain"
)

// unsupportedViteScaffolds are the create-vite templates that the committed manifests mark unsupported: each one's tsconfig
// extends a package that lives in node_modules, which Coach does not read. They are committed as generated, and no row asks them
// to read complete: each one is the proof of the named cause. The mark is the manifest's, so adding one needs no Go edit.
func unsupportedViteScaffolds() []npmExtendsScaffold {
	entries, err := os.ReadDir(scaffoldRoot)
	Expect(err).NotTo(HaveOccurred())
	var unsupported []npmExtendsScaffold
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), "create-vite-") {
			continue
		}
		if scaffold, marked := unsupportedScaffoldOf(filepath.Join(scaffoldRoot, entry.Name())); marked {
			unsupported = append(unsupported, scaffold)
		}
	}
	return unsupported
}

var bareExtends = regexp.MustCompile(`"extends"\s*:\s*"([^./"][^"]*)"`)

// unsupportedScaffoldOf reads a scaffold directory's manifest and, when it is marked unsupported, the tsconfig in the project
// root that extends a package and the package path it names.
func unsupportedScaffoldOf(directory string) (npmExtendsScaffold, bool) {
	var manifest scaffoldManifest
	data, err := os.ReadFile(filepath.Join(directory, "manifest.json"))
	Expect(err).NotTo(HaveOccurred())
	Expect(json.Unmarshal(data, &manifest)).To(Succeed())
	if manifest.Support != "unsupported" {
		return npmExtendsScaffold{}, false
	}
	configs, err := filepath.Glob(filepath.Join(directory, "project", "tsconfig*.json"))
	Expect(err).NotTo(HaveOccurred())
	for _, config := range configs {
		contents, readErr := os.ReadFile(config)
		Expect(readErr).NotTo(HaveOccurred())
		if match := bareExtends.FindSubmatch(contents); match != nil {
			return npmExtendsScaffold{template: manifest.Template, config: filepath.Base(config), specifier: string(match[1])}, true
		}
	}
	Fail("the scaffold " + manifest.Template + " is marked unsupported, but no tsconfig in it extends a package: " + manifest.Reason)
	return npmExtendsScaffold{}, false
}

type npmExtendsScaffold struct {
	template  string
	config    string
	specifier string
}

func npmExtendsScaffoldEntries() []TableEntry {
	var entries []TableEntry
	for _, scaffold := range unsupportedViteScaffolds() {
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
