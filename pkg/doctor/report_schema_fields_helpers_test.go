package doctor_test

import (
	"embed"
	"encoding/json"
	"io/fs"
	"slices"

	. "github.com/onsi/gomega"
	"golang.org/x/mod/semver"
)

type reportSchema map[string]any

func parseReportSchema(body []byte) reportSchema {
	var schema reportSchema
	Expect(json.Unmarshal(body, &schema)).To(Succeed())
	return schema
}

//go:embed schemas
var schemaFiles embed.FS

// newestSchema returns the schema of the highest spec_version under schemas/, and that version, its folder's name.
func newestSchema() ([]byte, string) {
	folders, err := schemaFiles.ReadDir("schemas")
	Expect(err).NotTo(HaveOccurred())
	versions := namesOfEntries(folders)
	newest := slices.MaxFunc(versions, func(a, b string) int { return semver.Compare("v"+a, "v"+b) })
	body, err := schemaFiles.ReadFile("schemas/" + newest + "/report.schema.json")
	Expect(err).NotTo(HaveOccurred())
	return body, newest
}

func namesOfEntries(entries []fs.DirEntry) []string {
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func fieldsOf(value any) map[string]any {
	fields, _ := value.(map[string]any)
	return fields
}

func textItems(value any) []string {
	items, _ := value.([]any)
	found := make([]string, 0, len(items))
	for _, item := range items {
		text, _ := item.(string)
		found = append(found, text)
	}
	return found
}

func namesOf(fields map[string]any) []string {
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	return names
}

func sameSet(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}
