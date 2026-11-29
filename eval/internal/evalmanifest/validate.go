package evalmanifest

import (
	"fmt"
	"strings"
)

const schemaVersion = "1"

// languages are the languages Coach has an analyzer for.
var languages = []string{"go", "typescript", "tsx"}

// Validate returns every problem of the manifest, in the order of its rows.
func (m Manifest) Validate() []Problem {
	var problems []Problem
	if m.SchemaVersion != schemaVersion {
		problems = append(problems, Problem{Field: "schema_version", Message: fmt.Sprintf("must be %q, got %q", schemaVersion, m.SchemaVersion)})
	}
	problems = append(problems, m.languageProblems()...)

	ids := map[string]bool{}
	for _, row := range m.Rows {
		ids[row.RowID] = true
	}
	seenIDs, seenPlaces := map[string]bool{}, map[string]string{}
	for i, row := range m.Rows {
		name := row.name(i)
		problems = append(problems, row.problems(name, ids)...)
		problems = append(problems, row.languageProblems(name, m.Language)...)
		problems = append(problems, duplicateProblems(row, name, seenIDs, seenPlaces)...)
	}
	return problems
}

func (m Manifest) languageProblems() []Problem {
	if len(m.Language) == 0 {
		return []Problem{{Field: "language", Message: "lists no language"}}
	}
	var problems []Problem
	for _, language := range m.Language {
		if !contains(languages, language) {
			problems = append(problems, Problem{Field: "language", Message: fmt.Sprintf("%q is not one of %s", language, strings.Join(languages, ", "))})
		}
	}
	return problems
}

// duplicateProblems reports a row_id used before, and a row naming a place an earlier row already names: the join key of
// design section 11 is (rule_id, path, subject, lines), and two rows with one key cannot be told apart by it.
func duplicateProblems(row Row, name string, seenIDs map[string]bool, seenPlaces map[string]string) []Problem {
	var problems []Problem
	if row.RowID != "" && seenIDs[row.RowID] {
		problems = append(problems, Problem{Row: name, Field: "row_id", Message: "is used by another row"})
	}
	seenIDs[row.RowID] = true
	if earlier, seen := seenPlaces[row.placeKey()]; seen {
		problems = append(problems, Problem{Row: name, Field: "subject", Message: fmt.Sprintf("names the same (rule_id, path, subject, lines) as row %s", earlier)})
	} else {
		seenPlaces[row.placeKey()] = name
	}
	return problems
}

func (r Row) placeKey() string {
	subject := ""
	if r.Subject != nil {
		subject = *r.Subject
	}
	return fmt.Sprintf("%s\x00%s\x00%s\x00%v", r.RuleID, r.Path, subject, r.Lines)
}

func (r Row) name(position int) string {
	if r.RowID == "" {
		return fmt.Sprintf("rows[%d]", position)
	}
	return r.RowID
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}
