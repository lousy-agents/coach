package request_test

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

var program string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "readingroom")
	if err != nil {
		panic(err)
	}
	program = filepath.Join(dir, "readingroom")
	out, err := exec.Command("go", "build", "-o", program, "example.com/readingroom/cmd/readingroom").CombinedOutput()
	if err != nil {
		panic(string(out))
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

type result struct {
	code           int
	stdout, stderr string
}

func (r result) lines() []string {
	return strings.Split(strings.TrimSuffix(r.stdout, "\n"), "\n")
}

// totals returns the last five lines: what was indexed and one per reason.
func (r result) totals(t *testing.T) []string {
	t.Helper()
	lines := r.lines()
	if len(lines) < 5 {
		t.Fatalf("exit %d, output has no line per reason: %q", r.code, r.stdout)
	}
	return lines[len(lines)-5:]
}

func readingroom(t *testing.T, args ...string) result {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if cmd.ProcessState == nil {
		t.Fatal(err)
	}
	return result{cmd.ProcessState.ExitCode(), stdout.String(), stderr.String()}
}

func folder(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func link(t *testing.T, target, name string) {
	t.Helper()
	if err := os.Symlink(target, name); err != nil {
		t.Fatal(err)
	}
}

func TestReasonsAreToldApart(t *testing.T) {
	outside := folder(t, map[string]string{"secret.txt": "treasure"})
	docs := folder(t, map[string]string{
		"a.txt":         "ferry harbour",
		"m/big.txt":     strings.Repeat("ab ", 20),
		"m/another.txt": strings.Repeat("cd ", 20),
		"photo.jpg":     "\xff\xd8\x00\x10",
		"z.txt":         "ferry",
	})
	link(t, filepath.Join(outside, "secret.txt"), filepath.Join(docs, "out.txt"))
	link(t, "nowhere.txt", filepath.Join(docs, "broken.txt"))
	index := filepath.Join(t.TempDir(), "index.json")

	got := readingroom(t, "index", "--out", index, "--max-bytes", "30", docs)
	if got.code != 3 {
		t.Errorf("exit %d, want 3; %s", got.code, got.stderr)
	}
	want := []string{"indexed 2 files, 2 words", "skipped missing: 1", "skipped too_large: 2", "skipped binary: 1", "skipped unreadable: 1"}
	if totals := got.totals(t); !slices.Equal(totals, want) {
		t.Errorf("totals = %q, want %q", totals, want)
	}
	prefixes := []string{"missing: broken.txt: ", "too_large: m/another.txt: ", "too_large: m/big.txt: ", "unreadable: out.txt: ", "binary: photo.jpg: "}
	lines := got.lines()
	if len(lines) != len(prefixes)+5 {
		t.Fatalf("output = %q", got.stdout)
	}
	for i, prefix := range prefixes {
		if message, ok := strings.CutPrefix(lines[i], prefix); !ok || strings.TrimSpace(message) == "" {
			t.Errorf("line %d = %q, want %q and a message", i+1, lines[i], prefix)
		}
	}
	if !strings.Contains(lines[0], syscall.ENOENT.Error()) {
		t.Errorf("%q does not have the message of the system", lines[0])
	}

	found := readingroom(t, "search", "--index", index, "ferry")
	if found.code != 0 || !strings.Contains(found.stdout, "a.txt") || !strings.Contains(found.stdout, "z.txt") {
		t.Errorf("the rest was not indexed: %+v", found)
	}
	if found := readingroom(t, "search", "--index", index, "treasure"); found.stdout != "" {
		t.Errorf("a file outside the folder was indexed: %q", found.stdout)
	}
}

func TestLimitAndEmptyFileAreNotSkipped(t *testing.T) {
	docs := folder(t, map[string]string{"exact.txt": "harbour", "empty.txt": ""})
	index := filepath.Join(t.TempDir(), "index.json")
	got := readingroom(t, "index", "--out", index, "--max-bytes", "7", docs)
	want := []string{"indexed 2 files, 1 words", "skipped missing: 0", "skipped too_large: 0", "skipped binary: 0", "skipped unreadable: 0"}
	if got.code != 0 || !slices.Equal(got.lines(), want) {
		t.Errorf("exit %d, output %q, want 0 and %q", got.code, got.lines(), want)
	}
	got = readingroom(t, "index", "--out", index, "--max-bytes", "6", docs)
	if totals := got.totals(t); got.code != 3 || totals[0] != "indexed 1 files, 0 words" || totals[2] != "skipped too_large: 1" {
		t.Errorf("one byte over the limit: exit %d, %q", got.code, totals)
	}
}

func TestNamedFiles(t *testing.T) {
	docs := folder(t, map[string]string{"a.txt": "ferry", "b.txt": "harbour"})
	index := filepath.Join(t.TempDir(), "index.json")
	got := readingroom(t, "index", "--out", index, docs, "gone.txt", "b.txt", "../b.txt")
	totals := got.totals(t)
	if got.code != 3 || totals[0] != "indexed 1 files, 1 words" || totals[1] != "skipped missing: 1" || totals[4] != "skipped unreadable: 1" {
		t.Errorf("exit %d, output %q", got.code, got.stdout)
	}
}

func TestNothingUsableStillWritesAnIndex(t *testing.T) {
	docs := folder(t, map[string]string{"photo.jpg": "\x00"})
	index := filepath.Join(t.TempDir(), "index.json")
	if got := readingroom(t, "index", "--out", index, docs); got.code != 3 {
		t.Errorf("exit %d, want 3: %q", got.code, got.stdout)
	}
	if got := readingroom(t, "search", "--index", index, "ferry"); got.code != 0 || got.stdout != "" {
		t.Errorf("search: %+v", got)
	}
}

func TestAFailedRunIsNotASkippedFile(t *testing.T) {
	docs := folder(t, map[string]string{"photo.jpg": "\x00"})
	tmp := t.TempDir()
	for name, args := range map[string][]string{
		"no folder":    {"index", "--out", filepath.Join(tmp, "x"), filepath.Join(docs, "gone")},
		"no place for": {"index", "--out", filepath.Join(tmp, "gone", "x"), docs},
	} {
		if got := readingroom(t, args...); got.code != 1 {
			t.Errorf("%s: exit %d, want 1", name, got.code)
		}
	}
	if got := readingroom(t, "index", docs); got.code != 2 {
		t.Errorf("no --out: exit %d, want 2", got.code)
	}
}

func TestManyFilesInTheSameOrderEveryTime(t *testing.T) {
	files := make(map[string]string)
	for _, letter := range strings.Split("abcdefghijklmnop", "") {
		files[letter+".txt"] = "ferry " + letter
		files[letter+".bin"] = "\x00"
	}
	docs := folder(t, files)
	index := filepath.Join(t.TempDir(), "index.json")
	first := readingroom(t, "index", "--out", index, docs)
	if totals := first.totals(t); totals[0] != "indexed 16 files, 17 words" || totals[3] != "skipped binary: 16" {
		t.Fatalf("totals = %q", totals)
	}
	if skipped := first.lines()[:16]; !slices.IsSorted(skipped) {
		t.Errorf("skipped files are not in the order of their paths: %q", skipped)
	}
	for range 5 {
		if again := readingroom(t, "index", "--out", index, docs); again.stdout != first.stdout {
			t.Fatalf("output changed from %q to %q", first.stdout, again.stdout)
		}
	}
}
