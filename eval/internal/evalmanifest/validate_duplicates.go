package evalmanifest

import "fmt"

// duplicateTracker finds a row_id used before, and a row naming a place an earlier row already names: the join key of
// design section 11 is (rule_id, path, subject, lines), and two rows with one key cannot be told apart by it.
type duplicateTracker struct {
	ids    map[string]bool
	places map[string]string
}

func newDuplicateTracker() *duplicateTracker {
	return &duplicateTracker{ids: map[string]bool{}, places: map[string]string{}}
}

func (t *duplicateTracker) problems(row Row, name string) []Problem {
	return append(t.idProblems(row, name), t.placeProblems(row, name)...)
}

func (t *duplicateTracker) idProblems(row Row, name string) []Problem {
	seen := row.RowID != "" && t.ids[row.RowID]
	t.ids[row.RowID] = true
	if seen {
		return []Problem{{Row: name, Field: "row_id", Message: "is used by another row"}}
	}
	return nil
}

func (t *duplicateTracker) placeProblems(row Row, name string) []Problem {
	key := row.placeKey()
	earlier, seen := t.places[key]
	if !seen {
		t.places[key] = name
		return nil
	}
	return []Problem{{Row: name, Field: "subject", Message: fmt.Sprintf("names the same (rule_id, path, subject, lines) as row %s", earlier)}}
}

func (r Row) placeKey() string {
	subject := ""
	if r.Subject != nil {
		subject = *r.Subject
	}
	return fmt.Sprintf("%s\x00%s\x00%s\x00%v", r.RuleID, r.Path, subject, r.Lines)
}
