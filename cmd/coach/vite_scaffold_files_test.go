package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	. "github.com/onsi/gomega"
)

type scaffoldManifest struct {
	Generator       string `json:"generator"`
	Version         string `json:"version"`
	Template        string `json:"template"`
	Command         string `json:"command"`
	GeneratedOn     string `json:"generated_on"`
	TypeScriptRange string `json:"typescript_range"`
	Support         string `json:"support"`
	Reason          string `json:"reason"`
}

func readScaffoldManifest(template string) (directory string, manifest scaffoldManifest) {
	matches, err := filepath.Glob(filepath.Join(scaffoldRoot, "create-vite-*-"+template))
	Expect(err).NotTo(HaveOccurred())
	Expect(matches).To(HaveLen(1), "exactly one committed scaffold for %s", template)
	data, err := os.ReadFile(filepath.Join(matches[0], "manifest.json"))
	Expect(err).NotTo(HaveOccurred())
	Expect(json.Unmarshal(data, &manifest)).To(Succeed())
	return matches[0], manifest
}

func scaffoldFiles(directory string) map[string]string {
	files := map[string]string{}
	root := filepath.Join(directory, "project")
	Expect(filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, readErr := os.ReadFile(path)
		Expect(readErr).NotTo(HaveOccurred())
		relative, relErr := filepath.Rel(root, path)
		Expect(relErr).NotTo(HaveOccurred())
		files[filepath.ToSlash(relative)] = string(data)
		return nil
	})).To(Succeed())
	return files
}

// satisfiesTilde is whether version satisfies a `~major.minor.patch` range: the same major and minor, a patch at or above.
func satisfiesTilde(version, rangeSpec string) bool {
	pattern := regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)`)
	have := pattern.FindStringSubmatch(version)
	want := pattern.FindStringSubmatch(strings.TrimPrefix(rangeSpec, "~"))
	if have == nil || want == nil || !strings.HasPrefix(rangeSpec, "~") {
		return false
	}
	patch, _ := strconv.Atoi(have[3])
	floor, _ := strconv.Atoi(want[3])
	return have[1] == want[1] && have[2] == want[2] && patch >= floor
}

func scaffoldDirectoryNames() []string {
	entries, err := os.ReadDir(scaffoldRoot)
	Expect(err).NotTo(HaveOccurred())
	var found []string
	for _, entry := range entries {
		if entry.IsDir() && strings.HasPrefix(entry.Name(), "create-vite-") {
			found = append(found, strings.TrimPrefix(entry.Name(), "create-vite-"))
		}
	}
	slices.Sort(found)
	return found
}

func expectedScaffoldDirectoryNames() []string {
	var expected []string
	for _, scaffold := range viteScaffolds {
		_, manifest := readScaffoldManifest(scaffold.template)
		ExpectWithOffset(1, manifest.Generator).To(Equal("create-vite"))
		ExpectWithOffset(1, manifest.Template).To(Equal(scaffold.template))
		ExpectWithOffset(1, manifest.Command).To(ContainSubstring("--template "+scaffold.template), "the manifest records the command")
		ExpectWithOffset(1, manifest.GeneratedOn).To(MatchRegexp(`^\d{4}-\d{2}-\d{2}$`))
		expected = append(expected, manifest.Version+"-"+scaffold.template)
	}
	for _, scaffold := range unsupportedViteScaffolds() {
		_, manifest := readScaffoldManifest(scaffold.template)
		expected = append(expected, manifest.Version+"-"+scaffold.template)
	}
	slices.Sort(expected)
	return expected
}
