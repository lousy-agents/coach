package evalmanifest

import "fmt"

const schemaVersion = "1"

// Validate returns every problem of the manifest, in the order of its rows.
func (m Manifest) Validate() []Problem {
	var problems []Problem
	if m.SchemaVersion != schemaVersion {
		problems = append(problems, Problem{Field: "schema_version", Message: fmt.Sprintf("must be %q, got %q", schemaVersion, m.SchemaVersion)})
	}
	problems = append(problems, m.languageProblems()...)

	ids := m.rowIDs()
	duplicates := newDuplicateTracker()
	for i, row := range m.Rows {
		name := row.name(i)
		problems = append(problems, row.problems(name, ids)...)
		problems = append(problems, row.languageProblems(name, m.Language)...)
		problems = append(problems, duplicates.problems(row, name)...)
	}
	return problems
}

func (m Manifest) rowIDs() map[string]bool {
	ids := map[string]bool{}
	for _, row := range m.Rows {
		ids[row.RowID] = true
	}
	return ids
}

func (r Row) name(position int) string {
	if r.RowID == "" {
		return fmt.Sprintf("rows[%d]", position)
	}
	return r.RowID
}
