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

func committedScaffoldDirectories() []string {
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

func committedScaffoldManifest(directory string) scaffoldManifest {
	var manifest scaffoldManifest
	data, err := os.ReadFile(filepath.Join(scaffoldRoot, directory, "manifest.json"))
	Expect(err).NotTo(HaveOccurred())
	Expect(json.Unmarshal(data, &manifest)).To(Succeed())
	return manifest
}

// registeredScaffolds is every scaffold in scaffolds.json, by template, whichever generator makes it.
func registeredScaffolds() map[string]scaffoldRegistryEntry {
	var registered map[string]json.RawMessage
	data, err := os.ReadFile(filepath.Join(scaffoldRoot, "scaffolds.json"))
	Expect(err).NotTo(HaveOccurred())
	Expect(json.Unmarshal(data, &registered)).To(Succeed())
	marks := map[string]scaffoldRegistryEntry{}
	for _, key := range []string{"scaffolds", "next_scaffolds", "react_router_scaffolds"} {
		var list []scaffoldRegistryEntry
		Expect(json.Unmarshal(registered[key], &list)).To(Succeed(), key)
		for _, entry := range list {
			marks[entry.Template] = entry
		}
	}
	return marks
}

func expectMarkedWithReason(directory string) {
	manifest := committedScaffoldManifest(directory)

	ExpectWithOffset(1, manifest.Support).To(BeElementOf("supported", "unsupported"), "%s", directory)
	if manifest.Support == "unsupported" {
		ExpectWithOffset(1, strings.TrimSpace(manifest.Reason)).NotTo(BeEmpty(), "%s: an unsupported scaffold says why", directory)
		return
	}
	ExpectWithOffset(1, manifest.Reason).To(BeEmpty(), "%s: a supported scaffold has no reason", directory)
}

func expectMarkedAsRegistered(directory string, marks map[string]scaffoldRegistryEntry) {
	manifest := committedScaffoldManifest(directory)
	entry, registered := marks[manifest.Template]

	ExpectWithOffset(1, registered).To(BeTrue(), "%s is not in scaffolds.json", directory)
	ExpectWithOffset(1, entry.Support).NotTo(BeEmpty(), "%s: scaffolds.json marks no support", directory)
	ExpectWithOffset(1, entry.Support).To(Equal(manifest.Support), "%s: scaffolds.json and manifest.json disagree", directory)
	ExpectWithOffset(1, entry.Reason).To(Equal(manifest.Reason), "%s", directory)
}

func viteTemplatesMarkedSupported() []string {
	var marked []string
	for _, directory := range committedScaffoldDirectories() {
		manifest := committedScaffoldManifest(directory)
		if strings.HasPrefix(directory, "create-vite-") && manifest.Support == "supported" {
			marked = append(marked, manifest.Template)
		}
	}
	slices.Sort(marked)
	return marked
}

func expectEveryScaffoldDirectory(expect func(directory string)) {
	for _, directory := range committedScaffoldDirectories() {
		expect(directory)
	}
}

func viteTemplatesWithExpectations() []string {
	var expected []string
	for _, scaffold := range viteScaffolds {
		expected = append(expected, scaffold.template)
	}
	slices.Sort(expected)
	return expected
}

// A committed scaffold says whether Coach supports it, in its own manifest and in the registry that regenerates it, so a reader
// of the fixtures and a tool that rewrites them can tell a supported scaffold from a known-unsupported one without reading a Go
// list (#1221).
var _ = Describe("Every committed scaffold records whether Coach supports it (#1221)", func() {
	It("marks each scaffold's manifest supported or unsupported, with a reason for an unsupported one only", func() {
		expectEveryScaffoldDirectory(expectMarkedWithReason)
	})

	It("marks each scaffold in scaffolds.json the same way as its manifest", func() {
		marks := registeredScaffolds()

		expectEveryScaffoldDirectory(func(directory string) { expectMarkedAsRegistered(directory, marks) })
	})

	It("marks supported exactly the create-vite scaffolds the specs hold expectations for", func() {
		Expect(viteTemplatesMarkedSupported()).To(Equal(viteTemplatesWithExpectations()), "a scaffold marked supported needs expectations, and one with expectations is marked supported")
	})
})
