package configauthoring

import (
	"os"
	"path/filepath"
	"testing"
)

type policyWrittenRow struct {
	name    string
	link    string
	written string
	want    writtenPolicy
}

func (row policyWrittenRow) run(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".lousy-agents"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "other.json"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if row.link != "" {
		if err := os.Link(filepath.Join(root, "other.json"), filepath.Join(root, filepath.FromSlash(row.link))); err != nil {
			t.Fatal(err)
		}
	}
	if got := policyWrittenAt(root, row.written); got != row.want {
		t.Fatalf("policyWrittenAt(%q) = %v, want %v", row.written, got, row.want)
	}
}

func TestPolicyWrittenAtDecidesByFileIdentityNotSpelling(t *testing.T) {
	rows := []policyWrittenRow{
		{"a name that is the default policy file under another name", DefaultSuggestConfigRel, "other.json", writtenDefaultPolicy},
		{"a name that is the root project.json under another name", legacyPolicyRel, "other.json", writtenLegacyPolicy},
		{"a file neither policy path names", "", "other.json", writtenNotRead},
	}
	for _, row := range rows {
		t.Run(row.name, row.run)
	}
}
