package evalmanifest

import "fmt"

// duplicateTracker finds a row_id used before, and a row naming a place an earlier row already names: the join key of
// design section 11 is (rule_id, path, subject, lines), and two rows with one key cannot be told apart by it.
type duplicateTracker struct {
	ids    map[string]bool
	places map[string]string
	counts map[string]countedRow
}

// countedRow is the first row of a (rule_id, path, subject) that gave a count, and the count it gave.
type countedRow struct {
	name  string
	count int
}

func newDuplicateTracker() *duplicateTracker {
	return &duplicateTracker{ids: map[string]bool{}, places: map[string]string{}, counts: map[string]countedRow{}}
}

func (t *duplicateTracker) problems(row Row, name string) []Problem {
	problems := append(t.idProblems(row, name), t.placeProblems(row, name)...)
	return append(problems, t.countProblems(row, name)...)
}

// countProblems rejects a count that differs from the count an earlier row gave for the same (rule_id, path, subject):
// count is defined over that triple whatever the lines, so two rows cannot both be right.
func (t *duplicateTracker) countProblems(row Row, name string) []Problem {
	if row.Count == nil {
		return nil
	}
	triple := row.tripleKey()
	earlier, counted := t.counts[triple]
	if !counted {
		t.counts[triple] = countedRow{name: name, count: *row.Count}
		return nil
	}
	if earlier.count == *row.Count {
		return nil
	}
	return []Problem{{Row: name, Field: "count", Message: fmt.Sprintf("is %d where row %s gives %d for the same (rule_id, path, subject): a count is defined over that triple, whatever the lines", *row.Count, earlier.name, earlier.count)}}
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
	return fmt.Sprintf("%s\x00%v", r.tripleKey(), r.Lines)
}

func (r Row) tripleKey() string {
	subject := ""
	if r.Subject != nil {
		subject = *r.Subject
	}
	return fmt.Sprintf("%s\x00%s\x00%s", r.RuleID, r.Path, subject)
}
