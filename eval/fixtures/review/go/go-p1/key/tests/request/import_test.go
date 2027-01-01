package request_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const stockBefore = `{"wines": [
  {"sku": "WHITE-0001", "name": "Riesling", "vintage": "2021", "count": 2},
  {"sku": "RED-0001", "name": "Barolo", "vintage": "2016", "count": 4}],
 "shelves": [{"code": "RED", "limit": 12}, {"code": "WHITE", "limit": 6}]}
`

const header = "sku,name,vintage,count\n"

var binary string

func TestMain(m *testing.M) {
	os.Exit(buildAndRun(m))
}

func buildAndRun(m *testing.M) int {
	dir, err := os.MkdirTemp("", "cellar-bin")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer os.RemoveAll(dir)
	binary = filepath.Join(dir, "cellar")
	if out, err := exec.Command("go", "build", "-o", binary, "example.com/cellar/cmd/cellar").CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build: %v\n%s", err, out)
		return 1
	}
	return m.Run()
}

type cellar struct {
	t    *testing.T
	dir  string
	path string
}

func newCellar(t *testing.T) cellar {
	t.Helper()
	dir := t.TempDir()
	c := cellar{t: t, dir: dir, path: filepath.Join(dir, "cellar.json")}
	if err := os.WriteFile(c.path, []byte(stockBefore), 0o600); err != nil {
		t.Fatal(err)
	}
	return c
}

func (c cellar) run(args ...string) (code int, stdout, stderr string) {
	c.t.Helper()
	cmd := exec.Command(binary, append([]string{"--file", c.path}, args...)...)
	cmd.Dir = c.dir
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		c.t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode(), out.String(), errOut.String()
}

func (c cellar) importNote(body string, flags ...string) (code int, stdout, stderr string) {
	c.t.Helper()
	note := filepath.Join(c.t.TempDir(), "note.csv")
	if err := os.WriteFile(note, []byte(body), 0o600); err != nil {
		c.t.Fatal(err)
	}
	return c.run(append(append([]string{"import"}, flags...), note)...)
}

type wine struct {
	SKU, Name, Vintage string
	Count              int
}

func (c cellar) wines() map[string]wine {
	c.t.Helper()
	body, err := os.ReadFile(c.path)
	if err != nil {
		c.t.Fatal(err)
	}
	var doc struct{ Wines []wine }
	if err := json.Unmarshal(body, &doc); err != nil {
		c.t.Fatal(err)
	}
	bySKU := make(map[string]wine)
	for _, w := range doc.Wines {
		bySKU[w.SKU] = w
	}
	return bySKU
}

func (c cellar) mustBeUntouched() {
	c.t.Helper()
	body, err := os.ReadFile(c.path)
	if err != nil || string(body) != stockBefore {
		c.t.Errorf("the stock file changed (%v):\n%s", err, body)
	}
	entries, err := os.ReadDir(c.dir)
	if err != nil || len(entries) != 1 {
		c.t.Errorf("the folder holds %v (%v), want the stock file only", entries, err)
	}
}

func TestImportAddsCountsAndNewWines(t *testing.T) {
	c := newCellar(t)
	code, out, errOut := c.importNote(header +
		"WHITE-0002,Sancerre,,1\n" +
		"RED-0001,Barolo,2016,6\n" +
		"WHITE-0002,Sancerre,,2\n")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if want := "RED-0001: 4 -> 10\nWHITE-0002: 0 -> 3\n"; out != want {
		t.Errorf("printed %q, want %q", out, want)
	}
	want := map[string]wine{
		"RED-0001":   {"RED-0001", "Barolo", "2016", 10},
		"WHITE-0001": {"WHITE-0001", "Riesling", "2021", 2},
		"WHITE-0002": {"WHITE-0002", "Sancerre", "NV", 3},
	}
	got := c.wines()
	if len(got) != len(want) {
		t.Errorf("stock = %v", got)
	}
	for sku, w := range want {
		if got[sku] != w {
			t.Errorf("%s = %v, want %v", sku, got[sku], w)
		}
	}
}

func TestShelfLimit(t *testing.T) {
	c := newCellar(t)
	code, _, errOut := c.importNote(header + "RED-0002,Rioja,2018,5\nRED-0001,Barolo,2016,3\nRED-0001,Barolo,2016,1\n")
	if code != 1 || !strings.Contains(errOut, "line 4") {
		t.Errorf("one bottle too many: exit %d, stderr %q", code, errOut)
	}
	c.mustBeUntouched()

	if code, _, errOut := c.importNote(header + "RED-0002,Rioja,2018,5\nRED-0001,Barolo,2016,3\n"); code != 0 {
		t.Fatalf("exactly the limit: exit %d, stderr %q", code, errOut)
	}
	if got := c.wines()["RED-0001"].Count; got != 7 {
		t.Errorf("RED-0001 has %d bottles, want 7", got)
	}
}

func TestWrongRowImportsNothing(t *testing.T) {
	for name, row := range map[string]string{
		"count in words": "RED-0002,Rioja,2018,six",
		"count of zero":  "RED-0002,Rioja,2018,0",
		"negative count": "RED-0002,Rioja,2018,-1",
		"unknown shelf":  "GIN-0001,Dry,,1",
		"missing field":  "RED-0002,Rioja,2018",
	} {
		t.Run(name, func(t *testing.T) {
			c := newCellar(t)
			code, _, errOut := c.importNote(header + "RED-0001,Barolo,2016,1\n" + row + "\nWHITE-0001,Riesling,2021,1\n")
			if code != 1 || !strings.Contains(errOut, "line 3") {
				t.Errorf("exit %d, stderr %q; want 1 and line 3", code, errOut)
			}
			c.mustBeUntouched()
		})
	}
}

func TestDryRunWritesNothing(t *testing.T) {
	c := newCellar(t)
	code, out, errOut := c.importNote(header+"WHITE-0002,Sancerre,2022,4\nRED-0001,Barolo,2016,1\n", "--dry-run")
	if want := "RED-0001: 4 -> 5\nWHITE-0002: 0 -> 4\n"; code != 0 || out != want {
		t.Errorf("exit %d, printed %q, want %q; stderr %q", code, out, want, errOut)
	}
	c.mustBeUntouched()

	code, _, errOut = c.importNote(header+"RED-0001,Barolo,2016,0\n", "--dry-run")
	if code != 1 || !strings.Contains(errOut, "line 2") {
		t.Errorf("wrong row: exit %d, stderr %q", code, errOut)
	}
}

func TestUnreadableNote(t *testing.T) {
	c := newCellar(t)
	if code, _, errOut := c.run("import", filepath.Join(c.dir, "none.csv")); code != 2 || errOut == "" {
		t.Errorf("missing note: exit %d, stderr %q", code, errOut)
	}
	if code, _, errOut := c.importNote("sku,count\nRED-0001,1\n"); code != 2 || errOut == "" {
		t.Errorf("wrong columns: exit %d, stderr %q", code, errOut)
	}
	c.mustBeUntouched()
}

func TestBackupOfTheDayIsKept(t *testing.T) {
	c := newCellar(t)
	for range 2 {
		if code, _, errOut := c.importNote(header + "RED-0001,Barolo,2016,1\n"); code != 0 {
			t.Fatalf("exit %d: %s", code, errOut)
		}
	}
	if got := c.wines()["RED-0001"].Count; got != 6 {
		t.Errorf("RED-0001 has %d bottles, want 6", got)
	}
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		body, err := os.ReadFile(filepath.Join(c.dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if string(body) == stockBefore {
			return
		}
	}
	t.Errorf("no copy of the first stock among %v", entries)
}
