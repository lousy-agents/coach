package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type scaffoldRegistryEntry struct {
	Template string `json:"template"`
	Support  string `json:"support"`
	Reason   string `json:"reason"`
}

// A committed scaffold says whether Coach supports it, in its own manifest and in the registry that regenerates it, so a reader
// of the fixtures and a tool that rewrites them can tell a supported scaffold from a known-unsupported one without reading a Go
// list (#1221).
var _ = Describe("Every committed scaffold records whether Coach supports it (#1221)", func() {
	scaffoldDirectories := func() []string {
		entries, err := os.ReadDir(scaffoldRoot)
		Expect(err).NotTo(HaveOccurred())
		var names []string
		for _, entry := range entries {
			if entry.IsDir() {
				names = append(names, entry.Name())
			}
		}
		return names
	}
	manifestOf := func(directory string) scaffoldManifest {
		var manifest scaffoldManifest
		data, err := os.ReadFile(filepath.Join(scaffoldRoot, directory, "manifest.json"))
		Expect(err).NotTo(HaveOccurred())
		Expect(json.Unmarshal(data, &manifest)).To(Succeed())
		return manifest
	}
	registry := func() map[string][]scaffoldRegistryEntry {
		var registered map[string]json.RawMessage
		data, err := os.ReadFile(filepath.Join(scaffoldRoot, "scaffolds.json"))
		Expect(err).NotTo(HaveOccurred())
		Expect(json.Unmarshal(data, &registered)).To(Succeed())
		entries := map[string][]scaffoldRegistryEntry{}
		for _, key := range []string{"scaffolds", "next_scaffolds", "react_router_scaffolds"} {
			var list []scaffoldRegistryEntry
			Expect(json.Unmarshal(registered[key], &list)).To(Succeed(), key)
			entries[key] = list
		}
		return entries
	}

	It("marks each scaffold's manifest supported or unsupported, with a reason for an unsupported one only", func() {
		for _, directory := range scaffoldDirectories() {
			manifest := manifestOf(directory)

			Expect(manifest.Support).To(BeElementOf("supported", "unsupported"), "%s", directory)
			if manifest.Support == "unsupported" {
				Expect(strings.TrimSpace(manifest.Reason)).NotTo(BeEmpty(), "%s: an unsupported scaffold says why", directory)
			} else {
				Expect(manifest.Reason).To(BeEmpty(), "%s: a supported scaffold has no reason", directory)
			}
		}
	})

	It("marks each scaffold in scaffolds.json the same way as its manifest", func() {
		marks := map[string]scaffoldRegistryEntry{}
		for _, entries := range registry() {
			for _, entry := range entries {
				marks[entry.Template] = entry
			}
		}
		for _, directory := range scaffoldDirectories() {
			manifest := manifestOf(directory)
			entry, registered := marks[manifest.Template]

			Expect(registered).To(BeTrue(), "%s is not in scaffolds.json", directory)
			Expect(entry.Support).NotTo(BeEmpty(), "%s: scaffolds.json marks no support", directory)
			Expect(entry.Support).To(Equal(manifest.Support), "%s: scaffolds.json and manifest.json disagree", directory)
			Expect(entry.Reason).To(Equal(manifest.Reason), "%s", directory)
		}
	})

	It("marks supported exactly the create-vite scaffolds the specs hold expectations for", func() {
		var marked []string
		for _, directory := range scaffoldDirectories() {
			if manifest := manifestOf(directory); strings.HasPrefix(directory, "create-vite-") && manifest.Support == "supported" {
				marked = append(marked, manifest.Template)
			}
		}
		var expected []string
		for _, scaffold := range viteScaffolds {
			expected = append(expected, scaffold.template)
		}
		slices.Sort(marked)
		slices.Sort(expected)

		Expect(marked).To(Equal(expected), "a scaffold marked supported needs expectations, and one with expectations is marked supported")
	})
})
