package request_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var ferrytimes string

func TestMain(m *testing.M) {
	bin, err := os.MkdirTemp("", "ferrytimes")
	if err != nil {
		panic(err)
	}
	ferrytimes = filepath.Join(bin, "ferrytimes")
	if out, err := exec.Command("go", "build", "-o", ferrytimes, "example.com/ferrytimes/cmd/ferrytimes").CombinedOutput(); err != nil {
		panic(string(out))
	}
	code := m.Run()
	_ = os.RemoveAll(bin)
	os.Exit(code)
}

func call(t *testing.T, args ...string) (status int, stdout, stderr string) {
	t.Helper()
	var out, errs strings.Builder
	cmd := exec.Command(ferrytimes, args...)
	cmd.Stdout, cmd.Stderr = &out, &errs
	if err := cmd.Run(); cmd.ProcessState == nil {
		t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode(), out.String(), errs.String()
}

func csv(t *testing.T, rows ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "table.csv")
	text := "route,sailing,departs,arrives,status\n"
	for _, row := range rows {
		text += row + "\n"
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

const steady = "Oban,1,07:30,08:16,running"

func TestExitStatusForEachLevel(t *testing.T) {
	old := csv(t, steady)
	next := map[string]string{
		"nothing":   old,
		"info":      csv(t, steady, "Oban,2,09:00,09:46,running"),
		"minor":     csv(t, "Oban,1,07:35,08:21,running"),
		"major":     csv(t, "Oban,1,09:30,10:16,running"),
		"withdrawn": csv(t),
		"cancelled": csv(t, "Oban,1,07:30,08:16,cancelled"),
	}
	rank := map[string]int{"nothing": 0, "info": 1, "minor": 2, "major": 3, "withdrawn": 3, "cancelled": 4}
	for change, file := range next {
		plain, wantOut, wantErr := call(t, old, file)
		if plain != 0 {
			t.Errorf("%s without the flag: exit %d, want 0", change, plain)
		}
		for _, level := range []string{"info", "minor", "major", "cancelled"} {
			want := 0
			if rank[change] >= rank[level] {
				want = 3
			}
			got, stdout, stderr := call(t, "--fail-on", level, old, file)
			if got != want {
				t.Errorf("change %s, --fail-on %s: exit %d, want %d", change, level, got, want)
			}
			if stdout != wantOut || stderr != wantErr {
				t.Errorf("change %s, --fail-on %s: output %q %q, without the flag %q %q", change, level, stdout, stderr, wantOut, wantErr)
			}
		}
	}
}

func TestProblemsOfTheOldTimetableDoNotCount(t *testing.T) {
	old := csv(t, "Oban,1,07:30,08:16,cancelled", "Oban,2,09:00,09:46,cancelled")
	next := csv(t, steady)
	for _, level := range []string{"info", "minor", "major", "cancelled"} {
		status, stdout, _ := call(t, "--fail-on", level, old, next)
		if status != 0 {
			t.Errorf("--fail-on %s: exit %d, want 0", level, status)
		}
		if !strings.Contains(stdout, "Oban 1") || !strings.Contains(stdout, "Oban 2") {
			t.Errorf("--fail-on %s: the problems are not printed: %q", level, stdout)
		}
	}
	mixed := csv(t, steady, "Oban,3,11:00,11:46,running")
	if status, _, _ := call(t, "--fail-on", "info", old, mixed); status != 3 {
		t.Errorf("a new sailing beside old problems, --fail-on info: exit %d, want 3", status)
	}
	if status, _, _ := call(t, "--fail-on", "minor", old, mixed); status != 0 {
		t.Errorf("a new sailing beside old problems, --fail-on minor: exit %d, want 0", status)
	}
}

func TestUnknownLevelIsFoundBeforeTheFilesAreRead(t *testing.T) {
	good, gone := csv(t, steady), filepath.Join(t.TempDir(), "gone.csv")
	kept := filepath.Join(t.TempDir(), "changes")
	for _, level := range []string{"severe", "", "3"} {
		for _, file := range []string{good, gone} {
			status, stdout, stderr := call(t, "--fail-on", level, "--history", kept, file, file)
			if status != 2 || stdout != "" || stderr == "" {
				t.Errorf("level %q: exit %d, stdout %q, stderr %q", level, status, stdout, stderr)
			}
			if strings.Contains(stderr, "gone.csv") {
				t.Errorf("level %q: the message is about a file: %q", level, stderr)
			}
		}
	}
	if _, err := os.Stat(kept); err == nil {
		t.Error("a comparison was kept")
	}
	_, _, stderr := call(t, "--fail-on", "severe", good, good)
	for _, want := range []string{"severe", "info", "minor", "major", "cancelled"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("the message does not name %q: %q", want, stderr)
		}
	}
}

func TestAFileThatCannotBeReadExitsOne(t *testing.T) {
	good := csv(t, steady)
	broken := csv(t, "Oban,1,late,08:16,cancelled")
	for name, file := range map[string]string{"gone": good + ".gone", "broken": broken, "a folder": t.TempDir()} {
		for _, files := range [][]string{{file, good}, {good, file}} {
			status, stdout, stderr := call(t, append([]string{"--fail-on", "info"}, files...)...)
			if status != 1 || stdout != "" || stderr == "" {
				t.Errorf("%s: exit %d, want 1, stdout %q, stderr %q", name, status, stdout, stderr)
			}
		}
	}
}

func TestHistoryIsKeptWhenTheGateStops(t *testing.T) {
	old, next := csv(t, steady), csv(t)
	kept := filepath.Join(t.TempDir(), "changes")
	if status, _, _ := call(t, "--fail-on", "major", "--history", kept, old, next); status != 3 {
		t.Errorf("exit %d, want 3", status)
	}
	if files, err := os.ReadDir(kept); err != nil || len(files) != 1 {
		t.Errorf("%d comparisons were kept, %v", len(files), err)
	}
	if status, _, _ := call(t, "--fail-on", "major", "--history", old, old, next); status != 1 {
		t.Errorf("history that cannot be kept: exit %d, want 1", status)
	}
}

func TestHelpAndVersion(t *testing.T) {
	status, stdout, stderr := call(t, "--help")
	if status != 0 || stderr != "" {
		t.Errorf("--help: exit %d, stderr %q", status, stderr)
	}
	for _, flag := range []string{"--fail-on", "--history", "--help", "--version"} {
		if !strings.Contains(stdout, flag) {
			t.Errorf("--help does not name %s: %q", flag, stdout)
		}
	}
	status, stdout, stderr = call(t, "--version")
	version, ok := strings.CutPrefix(stdout, "ferrytimes ")
	if status != 0 || stderr != "" || !ok || strings.TrimSpace(version) == "" || strings.Count(stdout, "\n") != 1 {
		t.Errorf("--version: exit %d, stdout %q, stderr %q", status, stdout, stderr)
	}
}
