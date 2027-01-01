package request

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var program string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "choirlib")
	if err != nil {
		panic(err)
	}
	program = filepath.Join(dir, "choirlib")
	if out, err := exec.Command("go", "build", "-o", program, "../../cmd/choirlib").CombinedOutput(); err != nil {
		panic(string(out))
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

type choir struct {
	t   *testing.T
	dir string
}

// newChoir has P001 with 10 copies, 4 of them lent, P002 with 5 and P003 with 7.
func newChoir(t *testing.T) choir {
	t.Helper()
	c := choir{t, t.TempDir()}
	for _, args := range [][]string{
		{"add", "-title", "Ave verum", "-composer", "Mozart", "-copies", "10"},
		{"add", "-title", "Locus iste", "-composer", "Bruckner", "-copies", "5"},
		{"add", "-title", "Abendlied", "-composer", "Rheinberger", "-copies", "7"},
		{"lend", "P001", "Ada", "4"},
	} {
		if code, _, stderr := c.run("", args...); code != 0 {
			t.Fatalf("%q: %s", args, stderr)
		}
	}
	return c
}

func (c choir) run(stdin string, args ...string) (code int, stdout, stderr string) {
	c.t.Helper()
	cmd := exec.Command(program, append([]string{"-data", "lib.json", "-today", "2026-01-10"}, args...)...)
	cmd.Dir = c.dir
	cmd.Stdin = strings.NewReader(stdin)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		c.t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode(), out.String(), errOut.String()
}

func (c choir) library() string {
	c.t.Helper()
	data, err := os.ReadFile(filepath.Join(c.dir, "lib.json"))
	if err != nil {
		c.t.Fatal(err)
	}
	return string(data)
}

func (c choir) files() int {
	c.t.Helper()
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		c.t.Fatal(err)
	}
	return len(entries)
}

func hasRow(out string, cells ...string) bool {
	for i, cell := range cells {
		cells[i] = regexp.QuoteMeta(cell)
	}
	return regexp.MustCompile(`(?m)^` + strings.Join(cells, `\s+`) + `$`).MatchString(out)
}

const differing = "piece,counted\nP001,4\nP003,8\n"

func TestReportWithoutApply(t *testing.T) {
	c := newChoir(t)
	before := c.library()

	code, out, stderr := c.run(differing, "stocktake", "-")

	if code != 3 || !strings.Contains(stderr, "-apply") {
		t.Errorf("code %d, stderr %q", code, stderr)
	}
	if !hasRow(out, "No", "Title", "Expected", "Counted", "Difference") ||
		!hasRow(out, "P001", "Ave verum", "6", "4", "-2") || !hasRow(out, "P003", "Abendlied", "7", "8", "+1") {
		t.Errorf("table:\n%s", out)
	}
	if !strings.HasSuffix(out, "\npieces counted: 2, copies missing: 2, extra: 1\nnot counted: P002\n") {
		t.Errorf("end of the report:\n%s", out)
	}
	if c.library() != before || c.files() != 1 {
		t.Error("the library was touched")
	}
}

func TestMatchingShelf(t *testing.T) {
	c := newChoir(t)
	before := c.library()
	sheet := "piece,counted\nP001,6\nP002,5\nP003,7\n"
	for _, args := range [][]string{{"stocktake", "-"}, {"stocktake", "-apply", "-"}} {
		code, out, stderr := c.run(sheet, args...)
		if code != 0 || out != "pieces counted: 3, copies missing: 0, extra: 0\n" {
			t.Errorf("%q: code %d, %s%s", args, code, out, stderr)
		}
		if len(args) == 2 && c.library() != before {
			t.Error("the library was touched without -apply")
		}
	}
	if c.files() != 1 {
		t.Error("an old version was kept although nothing changed")
	}
}

func TestApplyFromFile(t *testing.T) {
	c := newChoir(t)
	before := c.library()
	sheet := filepath.Join(t.TempDir(), "counts.csv")
	if err := os.WriteFile(sheet, []byte(differing), 0o600); err != nil {
		t.Fatal(err)
	}

	code, out, stderr := c.run("", "stocktake", "-apply", sheet)

	if code != 0 || !hasRow(out, "P001", "Ave verum", "6", "4", "-2") ||
		!strings.HasSuffix(out, "\nlibrary corrected, old version: lib-2026-01-10.json\n") {
		t.Fatalf("code %d, %s%s", code, out, stderr)
	}
	backup, err := os.ReadFile(filepath.Join(c.dir, "lib-2026-01-10.json"))
	if err != nil || string(backup) != before {
		t.Errorf("backup: %v\n%s", err, backup)
	}
	_, list, _ := c.run("", "list")
	if !hasRow(list, "P001", "Mozart", "Ave verum", "4", "8") || !hasRow(list, "P003", "Rheinberger", "Abendlied", "8", "8") ||
		!hasRow(list, "P002", "Bruckner", "Locus iste", "5", "5") {
		t.Errorf("list:\n%s", list)
	}
}

func TestBadSheetChangesNothing(t *testing.T) {
	c := newChoir(t)
	before := c.library()
	for _, sheet := range []string{"piece,counted\nP001,1\nP009,1\n", "piece,counted\nP001,1\nP002,few\n"} {
		code, _, stderr := c.run(sheet, "stocktake", "-apply", "-")
		if code != 1 || stderr == "" {
			t.Errorf("%q: code %d, stderr %q", sheet, code, stderr)
		}
	}
	if c.library() != before || c.files() != 1 {
		t.Error("the library was touched")
	}
	if code, _, stderr := c.run("", "stocktake"); code != 2 || strings.Contains(stderr, "unknown command") {
		t.Errorf("without a file: code %d, %q", code, stderr)
	}
}
