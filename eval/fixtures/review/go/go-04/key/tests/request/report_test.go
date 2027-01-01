package request_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

var binary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "ledgerline")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	binary = filepath.Join(dir, "ledgerline")
	code := 1
	if output, err := exec.Command("go", "build", "-o", binary, "example.com/ledgerline/cmd/ledgerline").CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build: %v\n%s", err, output)
	} else {
		code = m.Run()
	}
	if err := os.RemoveAll(dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(code)
}

func execute(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	cmd := exec.Command(binary, args...)
	cmd.Stdout, cmd.Stderr = &out, &errOut
	return exitCode(t, cmd), out.String(), errOut.String()
}

func exitCode(t *testing.T, cmd *exec.Cmd) int {
	t.Helper()
	var exit *exec.ExitError
	if err := cmd.Run(); err != nil && !errors.As(err, &exit) {
		t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode()
}

func folder(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func invoice(number, total string) string {
	return "number: " + number + "\ncustomer: Quay Books\nitem: Paper | 2 | 5.00\ntotal: " + total + "\n"
}

type problem struct {
	Severity, File, Rule, Message string
	Line                          *int
}

type document struct {
	Summary struct {
		Invoices, Errors, Warnings, Skipped *int
	}
	Problems []problem
	Skipped  []struct{ File, Reason string }
}

func decode(t *testing.T, text string) document {
	t.Helper()
	var doc document
	if err := json.Unmarshal([]byte(text), &doc); err != nil {
		t.Fatalf("standard output is not one JSON value: %v\n%s", err, text)
	}
	return doc
}

func checkCounts(t *testing.T, doc document, want ...int) {
	t.Helper()
	summary := doc.Summary
	for i, got := range []*int{summary.Invoices, summary.Errors, summary.Warnings, summary.Skipped} {
		name := []string{"invoices", "errors", "warnings", "skipped"}[i]
		if got == nil {
			t.Errorf("summary has no %s", name)
		} else if *got != want[i] {
			t.Errorf("summary %s = %d, want %d", name, *got, want[i])
		}
	}
}

func TestJSONHasAllPartsWhenThereIsNothingToReport(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"sound invoice": {"a.inv": invoice("1", "10.00")},
		"empty folder":  nil,
	} {
		t.Run(name, func(t *testing.T) {
			code, stdout, stderr := execute(t, "--format", "json", folder(t, files))
			if code != 0 || stderr != "" {
				t.Fatalf("exit %d: %s", code, stderr)
			}
			var parts map[string]json.RawMessage
			if err := json.Unmarshal([]byte(stdout), &parts); err != nil {
				t.Fatalf("%v:\n%s", err, stdout)
			}
			if len(parts) != 3 || string(parts["problems"]) != "[]" || string(parts["skipped"]) != "[]" {
				t.Errorf("want summary and two empty lists:\n%s", stdout)
			}
			checkCounts(t, decode(t, stdout), len(files), 0, 0, 0)
		})
	}
}

func mixedFolder(t *testing.T) string {
	t.Helper()
	return folder(t, map[string]string{
		"a.inv":     "number: 7\nitem: Paper | 0 | 5.00\ntotal: 0.00\n",
		"b.inv":     "number: 7\ncustomer: Quay Books\nitem: Paper | 2 | 5.00\n\n\n\n\n\nbad line\nitem: Ink\ntotal: 10.00\n",
		"c.inv":     invoice("8", "11.00"),
		"z.txt":     "",
		"notes.txt": "",
	})
}

func TestJSONOrderAndContent(t *testing.T) {
	dir := mixedFolder(t)
	code, stdout, stderr := execute(t, "--format", "json", dir)
	if code != 3 {
		t.Errorf("exit %d, want 3: %s", code, stderr)
	}
	doc := decode(t, stdout)
	checkCounts(t, doc, 3, 4, 2, 2)
	var got []string
	for _, p := range doc.Problems {
		if p.Line == nil {
			t.Fatalf("a problem has no line:\n%s", stdout)
		}
		if p.Message == "" {
			t.Errorf("a problem has no message:\n%s", stdout)
		}
		got = append(got, fmt.Sprintf("%s %s:%d %s", p.Severity, p.File, *p.Line, p.Rule))
	}
	want := []string{
		"error b.inv:1 duplicate", "error b.inv:9 syntax", "error b.inv:10 syntax", "error c.inv:4 total",
		"warning a.inv:0 missing", "warning a.inv:2 quantity",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("problems = %q\nwant       %q", got, want)
	}
	if len(doc.Skipped) != 2 || doc.Skipped[0].File != "notes.txt" || doc.Skipped[1].File != "z.txt" || doc.Skipped[0].Reason == "" {
		t.Errorf("skipped = %+v", doc.Skipped)
	}
}

func TestSameInputGivesSameBytes(t *testing.T) {
	for _, format := range []string{"text", "json"} {
		_, first, _ := execute(t, "--format", format, mixedFolder(t))
		if first == "" {
			t.Fatalf("%s: no report", format)
		}
		for range 5 {
			if _, again, _ := execute(t, "--format", format, mixedFolder(t)); again != first {
				t.Fatalf("%s: the report changed:\n%s\n%s", format, first, again)
			}
		}
	}
}

func TestTextIsTheDefault(t *testing.T) {
	dir := mixedFolder(t)
	plainCode, plain, _ := execute(t, dir)
	code, text, stderr := execute(t, "--format", "text", dir)
	if plainCode != 3 || code != 3 || text != plain || !strings.HasPrefix(text, "b.inv:1: error: duplicate: ") {
		t.Errorf("exit %d and %d: %s\n%s\n%s", plainCode, code, stderr, plain, text)
	}
}

func TestTextEscapesFileNamesEverywhere(t *testing.T) {
	dir := folder(t, map[string]string{
		"a\x1b[31m.inv":  invoice("1", "10.00"),
		"b\x1b[2J.inv":   invoice("1", "10.00"),
		"c\nd.inv":       "customer: Quay Books\nitem: Paper | 2 | 5.00\ntotal: 10.00\n",
		"n\x1b]0;x.txt":  "",
		"Bücher's 1.txt": "",
	})
	code, stdout, stderr := execute(t, dir)
	if code != 3 {
		t.Errorf("exit %d, want 3: %s", code, stderr)
	}
	if strings.ContainsRune(stdout, 0x1b) {
		t.Errorf("an escape character is printed raw: %q", stdout)
	}
	for _, want := range []string{`a\x1b[31m.inv`, `b\x1b[2J.inv:1: `, `c\nd.inv: `, `n\x1b]0;x.txt: `, `Bücher's 1.txt: `} {
		if !strings.Contains(stdout, want) {
			t.Errorf("no %s in:\n%q", want, stdout)
		}
	}
}

func TestJSONKeepsTheRealFileName(t *testing.T) {
	const name = "n\x1b[31m <&>.txt"
	_, stdout, stderr := execute(t, "--format", "json", folder(t, map[string]string{name: ""}))
	if doc := decode(t, stdout); len(doc.Skipped) != 1 || doc.Skipped[0].File != name {
		t.Errorf("skipped = %+v, want %q: %s", doc.Skipped, name, stderr)
	}
}

func TestUnknownFormatIsAWrongCommandLine(t *testing.T) {
	dir := folder(t, map[string]string{"a.inv": invoice("1", "11.00")})
	for _, format := range []string{"xml", "JSON", ""} {
		saved := filepath.Join(t.TempDir(), "report")
		code, stdout, stderr := execute(t, "--save", saved, "--format", format, dir)
		if code != 2 || stdout != "" || stderr == "" {
			t.Errorf("%q: exit %d, stdout %q, stderr %q", format, code, stdout, stderr)
		}
		if _, err := os.Stat(saved); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%q: a report was saved: %v", format, err)
		}
	}
}

func TestWarningsAloneExitZero(t *testing.T) {
	dir := folder(t, map[string]string{"a.inv": "number: 1\nitem: Paper | 2 | 5.00\ntotal: 10.00\n"})
	for _, format := range []string{"text", "json"} {
		if code, _, stderr := execute(t, "--format", format, dir); code != 0 {
			t.Errorf("%s: exit %d, want 0: %s", format, code, stderr)
		}
	}
}

func TestSaveKeepsTheChosenFormat(t *testing.T) {
	dir := mixedFolder(t)
	for _, format := range []string{"text", "json"} {
		saved := filepath.Join(t.TempDir(), "report")
		code, stdout, stderr := execute(t, "--format", format, "--save", saved, dir)
		if code != 3 {
			t.Errorf("%s: exit %d, want 3: %s", format, code, stderr)
		}
		if got, err := os.ReadFile(saved); err != nil || string(got) != stdout {
			t.Errorf("%s: saved %q, %v; printed %q", format, got, err, stdout)
		}
	}
}

func TestReportThatCannotBeWrittenExitsOne(t *testing.T) {
	for name, total := range map[string]string{"clean": "10.00", "with errors": "11.00"} {
		dir := folder(t, map[string]string{"a.inv": invoice("1", total)})
		for _, format := range []string{"text", "json"} {
			t.Run(name+" "+format, func(t *testing.T) {
				code, _, stderr := execute(t, "--format", format, "--save", filepath.Join(dir, "none", "report"), dir)
				if code != 1 || stderr == "" {
					t.Errorf("cannot save: exit %d, stderr %q", code, stderr)
				}
				if format == "text" {
					checkFullDevice(t, dir)
				}
			})
		}
	}
}

func checkFullDevice(t *testing.T, args ...string) {
	t.Helper()
	full, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
	if err != nil {
		t.Skipf("no device that refuses writes: %v", err)
	}
	defer full.Close()
	var stderr bytes.Buffer
	cmd := exec.Command(binary, args...)
	cmd.Stdout, cmd.Stderr = full, &stderr
	if code := exitCode(t, cmd); code != 1 || stderr.Len() == 0 {
		t.Errorf("cannot print: exit %d, stderr %q", code, stderr.String())
	}
}
