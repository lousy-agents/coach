package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTheFilesThatPinNodeAreTold(t *testing.T) {
	cases := map[string]struct{ file, contents, want string }{
		"mise.toml with a node tool":            {"mise.toml", "[tools]\nnode = \"24\"\n", "mise.toml"},
		"mise.toml with a quoted node key":      {"mise.toml", "[tools]\n\"node\" = \"24\"\n", "mise.toml"},
		"mise.toml with another tool":           {"mise.toml", "[tools]\ngo = \"1.25\"\n", ""},
		"mise.toml with node outside the tools": {"mise.toml", "[env]\nnode = \"24\"\n[tools]\ngo = \"1\"\n", ""},
		"mise.toml with node commented out":     {"mise.toml", "[tools]\n# node = \"24\"\n", ""},
		".tool-versions with nodejs":            {".tool-versions", "golang 1.25.0\nnodejs 24.1.0\n", ".tool-versions"},
		".tool-versions with node":              {".tool-versions", "node 24\n", ".tool-versions"},
		".tool-versions without a version":      {".tool-versions", "nodejs\n", ""},
		".tool-versions with another tool":      {".tool-versions", "golang 1.25.0\n", ""},
		".nvmrc with a version":                 {".nvmrc", "24\n", ".nvmrc"},
		".nvmrc with only a comment":            {".nvmrc", "# none\n", ""},
		".nvmrc empty":                          {".nvmrc", "", ""},
		".node-version with a version":          {".node-version", "24.1.0", ".node-version"},
	}
	for name, c := range cases {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, c.file), []byte(c.contents), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := repositoryNodePin(root); got != c.want {
			t.Errorf("%s: repositoryNodePin = %q, want %q", name, got, c.want)
		}
	}
}

func TestAPinThatIsNotARegularFileIsNotRead(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, ".nvmrc")); err != nil {
		t.Fatal(err)
	}

	if got := repositoryNodePin(root); got != "" {
		t.Errorf("repositoryNodePin = %q for a link, want none: the file is not the repository's", got)
	}
}

func TestThePinIsJoinedToTheDetailThatTheCheckAlreadyHas(t *testing.T) {
	if got := joinedDetail("node --version timed out", "mise.toml pins node"); got != "node --version timed out; mise.toml pins node" {
		t.Errorf("joinedDetail = %q", got)
	}
	if got := joinedDetail("", "x"); got != "x" {
		t.Errorf("joinedDetail with no first = %q", got)
	}
	if got := joinedDetail("x", ""); got != "x" {
		t.Errorf("joinedDetail with no second = %q", got)
	}
}
