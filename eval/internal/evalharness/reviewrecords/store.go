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
	"slices"
	"strings"
)

// Store writes raw records, one file each. Dir is meant to be committed. HeldDir stays on the owner's machine and takes
// the records with private data. Known lists values that identify this host or its account; it may not be empty,
// because an account that could not be read would otherwise go unchecked.
type Store struct {
	Dir     string
	HeldDir string
	Known   []string
}

// Receipt says where a record went. HeldBack is empty when it went to the committed directory.
type Receipt struct {
	Path     string
	SHA256   string
	HeldBack []Hit
}

// heldNotice stands in the committed directory for a record that was held back.
type heldNotice struct {
	SchemaVersion string `json:"schema_version"`
	RunID         string `json:"run_id"`
	BlockID       string `json:"block_id"`
	Step          string `json:"step"`
	Repeat        int    `json:"repeat"`
	Attempt       int    `json:"attempt"`
	HeldBack      []Hit  `json:"held_back"`
}

// Write validates, syncs and hashes one record. A record with private data goes to HeldDir, and a notice with the kinds
// and places, never the values, goes to Dir. A record that exists already, clean or held, is never replaced: the error
// is then fs.ErrExist, and a rerun needs a new attempt number. A crash between the record and its notice leaves a held
// record that is not listed, so resuming has to look in both directories.
func (s Store) Write(record Record) (Receipt, error) {
	if err := s.check(); err != nil {
		return Receipt{}, err
	}
	data, err := Encode(record)
	if err != nil {
		return Receipt{}, err
	}
	hits, err := scan(data, s.Known)
	if err != nil {
		return Receipt{}, err
	}
	slices.SortFunc(hits, func(a, b Hit) int { return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Kind, b.Kind)) })

	name := fmt.Sprintf("%s.%s.%d.%d", record.BlockID, record.Step, record.Repeat, record.Attempt)
	clean, held, notice := filepath.Join(s.Dir, name+".json"), filepath.Join(s.HeldDir, name+".json"), filepath.Join(s.Dir, name+".held.json")
	for _, path := range []string{clean, held, notice} {
		if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
			return Receipt{}, fmt.Errorf("raw record %s: %w", name, cmp.Or(err, fs.ErrExist))
		}
	}
	receipt := Receipt{Path: clean, SHA256: SHA256(data), HeldBack: hits}
	if len(hits) == 0 {
		return receipt, writeNew(clean, data, 0o644)
	}
	receipt.Path = held
	if err := writeNew(held, data, 0o600); err != nil {
		return Receipt{}, err
	}
	return receipt, s.writeNotice(notice, heldNotice{
		SchemaVersion: "1", RunID: record.RunID, BlockID: record.BlockID, Step: record.Step, Repeat: record.Repeat, Attempt: record.Attempt, HeldBack: hits,
	})
}

func (s Store) writeNotice(path string, notice heldNotice) error {
	data, err := json.Marshal(notice)
	if err != nil {
		return err
	}
	private, err := scan(data, s.Known)
	if err != nil {
		return err
	}
	if len(private) > 0 {
		return fmt.Errorf("the record was held back but cannot be listed: %s is private (%s)", private[0].Path, private[0].Kind)
	}
	return writeNew(path, append(data, '\n'), 0o644)
}

func (s Store) check() error {
	if len(s.Known) == 0 || slices.Contains(s.Known, "") {
		return errors.New("the known private values of this host are missing or empty")
	}
	if s.Dir == "" || s.HeldDir == "" {
		return errors.New("both the committed and the held directory are needed")
	}
	dir, err := filepath.Abs(s.Dir)
	if err != nil {
		return err
	}
	held, err := filepath.Abs(s.HeldDir)
	if err != nil {
		return err
	}
	if strings.HasPrefix(held+string(filepath.Separator), dir+string(filepath.Separator)) {
		return errors.New("the held directory must be outside the committed one")
	}
	return nil
}

// SHA256 is the lowercase hexadecimal hash of data.
func SHA256(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
