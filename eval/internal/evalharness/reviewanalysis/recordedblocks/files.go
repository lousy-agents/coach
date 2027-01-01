package recordedblocks

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

var gradesName = regexp.MustCompile(`\.grades\.[0-9]+(\.held)?$`)

// recorded is one raw record, its grades when it has any, and the hash of the file.
type recorded struct {
	reviewrecords.Record
	sha256 string
	grades *reviewrecords.Grades
}

type files struct {
	records  map[string]*recorded
	held     []string
	regraded []string
	grades   []reviewrecords.Grades
	sha256   string
	// rawSHA256 leaves the grades out, because a run is hashed before it is graded.
	rawSHA256 string
}

// readFiles reads a directory that a reviewrecords.Store wrote.
func readFiles(dir string) (files, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return files{}, err
	}
	found := files{records: map[string]*recorded{}}
	var listing, rawListing strings.Builder
	for _, entry := range entries {
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return files{}, err
		}
		line := fmt.Sprintf("%s  %s\n", reviewrecords.SHA256(data), entry.Name())
		listing.WriteString(line)
		name, isJSON := strings.CutSuffix(entry.Name(), ".json")
		if isJSON && !gradesName.MatchString(name) {
			rawListing.WriteString(line)
		}
		heldName, isHeld := strings.CutSuffix(name, ".held")
		switch {
		case !isJSON:
		case isHeld:
			found.held = append(found.held, heldName)
		case gradesName.MatchString(name):
			graded, err := reviewrecords.DecodeGrades(data)
			if err != nil {
				return files{}, fmt.Errorf("%s: %w", entry.Name(), err)
			}
			found.grades = append(found.grades, graded)
		default:
			record, err := reviewrecords.Decode(data)
			if err != nil {
				return files{}, fmt.Errorf("%s: %w", entry.Name(), err)
			}
			found.records[name] = &recorded{Record: record, sha256: reviewrecords.SHA256(data)}
		}
	}
	found.sha256 = reviewrecords.SHA256([]byte(listing.String()))
	found.rawSHA256 = reviewrecords.SHA256([]byte(rawListing.String()))
	return found, nil
}

// attach gives each record its highest grading.
func (f *files) attach() error {
	for _, grades := range f.grades {
		record, ok := f.records[grades.Record]
		if !ok && slices.Contains(f.held, grades.Record) {
			continue
		}
		if !ok {
			return fmt.Errorf("%s: grades of a record that is not here", grades.Record)
		}
		if grades.RecordSHA256 != record.sha256 {
			return fmt.Errorf("%s: these grades graded another version of the record", grades.Record)
		}
		if record.grades != nil && !slices.Contains(f.regraded, grades.Record) {
			f.regraded = append(f.regraded, grades.Record)
		}
		if record.grades == nil || grades.Grading > record.grades.Grading {
			record.grades = &grades
		}
	}
	return nil
}

// RawHash is the hash of the records in dir without their grades: SHA-256 of one "<sha256>  <name>" line per file, in
// the order of the names.
func RawHash(dir string) (string, error) {
	read, err := readFiles(dir)
	return read.rawSHA256, err
}
