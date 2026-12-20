package doctor_test

import (
	"encoding/json"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/gomega"
)

const specDir = "spec"

// embeddedSpecTree copies the embedded spec files into a MapFS a spec can change without touching the package's own
// data.
func embeddedSpecTree() fstest.MapFS {
	tree := fstest.MapFS{}
	Expect(fs.WalkDir(doctor.SpecFiles, specDir, copyInto(tree))).To(Succeed())
	return tree
}

func copyInto(tree fstest.MapFS) fs.WalkDirFunc {
	return func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		body, err := fs.ReadFile(doctor.SpecFiles, p)
		tree[p] = &fstest.MapFile{Data: body}
		return err
	}
}

// editSpecFile decodes one spec file into generic JSON, lets edit change it, and writes it back.
func editSpecFile(tree fstest.MapFS, name string, edit func(doc map[string]any)) {
	var doc map[string]any
	Expect(json.Unmarshal(tree[specDir+"/"+name].Data, &doc)).To(Succeed())
	edit(doc)
	body, err := json.Marshal(doc)
	Expect(err).NotTo(HaveOccurred())
	tree[specDir+"/"+name] = &fstest.MapFile{Data: body}
}

func listAt(doc map[string]any, key string, index int) map[string]any {
	return doc[key].([]any)[index].(map[string]any)
}

func firstCriterion(doc map[string]any) map[string]any { return listAt(doc, "criteria", 0) }

// firstWhere returns the first entry of doc[key] whose field equals value.
func firstWhere(doc map[string]any, key, field string, value any) map[string]any {
	items := doc[key].([]any)
	index := slices.IndexFunc(items, func(item any) bool { return item.(map[string]any)[field] == value })
	Expect(index).NotTo(Equal(-1), "no %s entry has %s %v", key, field, value)
	return items[index].(map[string]any)
}

func criterionUsing(doc map[string]any, method string) map[string]any {
	return firstWhere(doc, "criteria", "check_method", method)
}

func firstExactLocation(doc map[string]any) map[string]any {
	return firstWhere(doc, "locations", "match", "exact")
}

func loadSpecError(tree fstest.MapFS) error {
	_, err := doctor.LoadSpec(tree)
	return err
}

func mapKeys(tree fstest.MapFS) []string {
	keys := make([]string, 0, len(tree))
	for key := range tree {
		keys = append(keys, key)
	}
	return keys
}

func filesOnDisk(dir string) []string {
	var files []string
	Expect(filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files = append(files, filepath.ToSlash(p))
		}
		return err
	})).To(Succeed())
	return files
}

// unreadSpecFiles lists the files under spec/ that no decoder reads. The library ignores them, so this check is what
// keeps one from being embedded unnoticed.
func unreadSpecFiles(tree fstest.MapFS) []string {
	var unread []string
	for name := range tree {
		if !slices.Contains(doctor.SpecFileNames(), strings.TrimPrefix(name, specDir+"/")) {
			unread = append(unread, name)
		}
	}
	return unread
}

func missingSpecFiles(tree fstest.MapFS) []string {
	var missing []string
	for _, name := range doctor.SpecFileNames() {
		if _, found := tree[specDir+"/"+name]; !found {
			missing = append(missing, specDir+"/"+name)
		}
	}
	return missing
}
