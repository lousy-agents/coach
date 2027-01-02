package reviewrecords

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Store writes raw records and their grades, one file each. Dir is meant to be committed. HeldDir stays on the owner's
// machine, outside any git repository, and takes what holds private data. Known lists values that identify this host or
// its account, and may not be empty. TermsFile, when set, names a private list of further terms, one per line.
//
// One writer at a time may write a given run. A caller that gets an error has to keep the run itself: nothing invalid
// is saved.
type Store struct {
	Dir       string
	HeldDir   string
	Known     []string
	TermsFile string
}

// Receipt says where a file went. HeldBack is empty when it went to the committed directory.
type Receipt struct {
	Path     string
	SHA256   string
	HeldBack []Hit
}

// heldNotice stands in the committed directory for a file that was held back.
type heldNotice struct {
	SchemaVersion string `json:"schema_version"`
	Name          string `json:"name"`
	HeldBack      []Hit  `json:"held_back"`
}

// Name is the record's file name without its extension, and what its grades refer to it by.
func (r Record) Name() string {
	step := r.Step
	if r.Reviewer != nil {
		step += "." + *r.Reviewer
	}
	return fmt.Sprintf("%s.%s.%d.%d", r.BlockID, step, r.Repeat, r.Attempt)
}

// Write validates, syncs and hashes one record. A record with private data goes to HeldDir, and a notice with the kinds
// and places, never the values, goes to Dir. Nothing that exists already, clean or held, is ever replaced: the error is
// then fs.ErrExist.
func (s Store) Write(record Record) (Receipt, error) {
	data, err := Encode(record)
	if err != nil {
		return Receipt{}, fmt.Errorf("raw record: %w", err)
	}
	return s.write(record.Name(), data)
}

// WriteGrades is Write for the grades of a record.
func (s Store) WriteGrades(grades Grades) (Receipt, error) {
	data, err := EncodeGrades(grades)
	if err != nil {
		return Receipt{}, fmt.Errorf("grades: %w", err)
	}
	return s.write(fmt.Sprintf("%s.grades.%d", grades.Record, grades.Grading), data)
}

func (s Store) write(name string, data []byte) (Receipt, error) {
	if err := s.checkDirectories(); err != nil {
		return Receipt{}, err
	}
	own, err := s.ownValues()
	if err != nil {
		return Receipt{}, err
	}
	hits, err := scan(data, own)
	if err != nil {
		return Receipt{}, err
	}
	clean, held, notice := filepath.Join(s.Dir, name+".json"), filepath.Join(s.HeldDir, name+".json"), filepath.Join(s.Dir, name+".held.json")
	for _, path := range []string{clean, held, notice} {
		if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
			return Receipt{}, cmp.Or(err, fs.ErrExist)
		}
	}
	if len(hits) == 0 {
		return Receipt{Path: clean, SHA256: SHA256(data)}, writeNew(clean, data, 0o755, 0o644)
	}
	// The notice comes first, so that a crash in between leaves a run that is listed and missing, not one that is
	// missing without a sign.
	noticeErr := writeNotice(notice, heldNotice{SchemaVersion: "1", Name: name, HeldBack: hits}, own)
	return Receipt{Path: held, SHA256: SHA256(data), HeldBack: hits}, errors.Join(noticeErr, writeNew(held, data, 0o700, 0o600))
}

func writeNotice(path string, notice heldNotice, own ownValues) error {
	data, err := json.Marshal(notice)
	if err != nil {
		return err
	}
	private, err := scan(data, own)
	if err != nil {
		return err
	}
	if len(private) > 0 {
		return fmt.Errorf("held back but not listed: its %s is private (%s)", private[0].Path, private[0].Kind)
	}
	return writeNew(path, append(data, '\n'), 0o755, 0o644)
}

// SHA256 is the lowercase hexadecimal hash of data.
func SHA256(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Scan looks for private data in a JSON document that is not a record, by the same rules as Write.
func (s Store) Scan(data []byte) ([]Hit, error) {
	own, err := s.ownValues()
	if err != nil {
		return nil, err
	}
	return scan(data, own)
}

// WriteDocument is Write for a JSON document that is neither a record nor its grades.
func (s Store) WriteDocument(name string, data []byte) (Receipt, error) { return s.write(name, data) }
