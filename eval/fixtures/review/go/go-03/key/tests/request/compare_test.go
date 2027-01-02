package request

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var program string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "birdcount")
	if err != nil {
		panic(err)
	}
	program = filepath.Join(dir, "birdcount")
	if out, err := exec.Command("go", "build", "-o", program, "../../cmd/birdcount").CombinedOutput(); err != nil {
		panic(string(out))
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func birdcount(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	cmd := exec.Command(program, args...)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode(), out.String(), errOut.String()
}

func write(t *testing.T, name, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func lists(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{
		"old/weir1.txt":  "site: Weir\ndate: 2024-10-01\nobserver: Ada\nTeal 40\nCoot 12\nSmew 2\n",
		"old/weir2.txt":  "site: Weir\ndate: 2025-03-31\nobserver: Ada\nTeal 35\n",
		"old/marsh.txt":  "site: Marsh\ndate: 2025-01-10\nobserver: Ben\nCoot 8\n",
		"old/gone.txt":   "site: Old pond\ndate: 2025-01-10\nobserver: Ben\nTeal 900\n",
		"new/weir.txt":   "site: WEIR\ndate: 2026-01-10\nobserver: Ada\nTeal 10\nCoot 13\nSmew 1\n",
		"new/marsh.txt":  "site: marsh\ndate: 2025-10-01\nobserver: Ben\nCoot 8\nWigeon 30\n",
		"new/fresh.txt":  "site: New pond\ndate: 2026-02-10\nobserver: Ben\nTeal 900\n",
		"new/summer.txt": "site: Weir\ndate: 2025-06-10\nobserver: Ben\nTeal 700\n",
		"new/april.txt":  "site: Weir\ndate: 2026-04-01\nobserver: Ben\nTeal 700\n",
	} {
		write(t, filepath.Join(dir, name), text)
	}
	return dir
}

func squeeze(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.Join(strings.Fields(line), " ")
	}
	return strings.Join(lines, "\n")
}

func TestCompare(t *testing.T) {
	code, out, stderr := birdcount(t, "compare", lists(t), "2024/25", "2025/26")
	want := `Species 2024/25 2025/26 Change Trend
Teal 40 10 -75% decline
Wigeon 0 30 new increase
Coot 20 21 +5% stable
Smew 2 1 -50% too few
4 species: 1 decline, 1 increase, 1 stable, 1 too few
sites visited in both winters: 2
left out: New pond, Old pond
`
	if code != 0 || squeeze(out) != want {
		t.Errorf("code %d, %s\n%s", code, stderr, out)
	}
}

func TestLeast(t *testing.T) {
	code, out, stderr := birdcount(t, "compare", "-least", "2", lists(t), "2024/25", "2025/26")
	if code != 0 || !strings.Contains(squeeze(out), "\nSmew 2 1 -50% decline\n") {
		t.Errorf("code %d, %s\n%s", code, stderr, out)
	}
	code, out, stderr = birdcount(t, "compare", "-least", "31", lists(t), "2024/25", "2025/26")
	if code != 0 || !strings.Contains(out, "\n4 species: 1 decline, 3 too few\n") {
		t.Errorf("code %d, %s\n%s", code, stderr, out)
	}
}

func TestCSV(t *testing.T) {
	dir, file := lists(t), filepath.Join(t.TempDir(), "trends.csv")
	code, out, stderr := birdcount(t, "compare", "-csv", file, dir, "2024/25", "2025/26")
	if code != 0 || !strings.Contains(out, "sites visited in both winters: 2") {
		t.Fatalf("code %d, %s\n%s", code, stderr, out)
	}
	want := "Species,2024/25,2025/26,Change,Trend\nTeal,40,10,-75%,decline\nWigeon,0,30,new,increase\n" +
		"Coot,20,21,+5%,stable\nSmew,2,1,-50%,too few\n"
	if got, err := os.ReadFile(file); err != nil || string(got) != want {
		t.Errorf("%v\n%s", err, got)
	}

	write(t, file, "mine")
	code, out, stderr = birdcount(t, "compare", "-csv", file, dir, "2024/25", "2025/26")
	if code != 1 || out != "" || stderr == "" {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, stderr)
	}
	if got, err := os.ReadFile(file); err != nil || string(got) != "mine" {
		t.Errorf("%v\n%s", err, got)
	}
}

func TestErrors(t *testing.T) {
	dir := lists(t)
	if code, _, stderr := birdcount(t, "compare", dir, "2023/24", "2025/26"); code != 1 || !strings.Contains(stderr, "no site was visited in both") {
		t.Errorf("code %d, %s", code, stderr)
	}
	for _, args := range [][]string{
		{"2025/26", "2024/25"}, {"2025/26", "2025/26"}, {"2024", "2025/26"}, {"2024/25", "2025/27"}, {"2024/25"},
	} {
		code, _, stderr := birdcount(t, append([]string{"compare", dir}, args...)...)
		if code != 2 || strings.Contains(stderr, "unknown command") {
			t.Errorf("%q: code %d, %s", args, code, stderr)
		}
	}
	write(t, filepath.Join(dir, "new", "bad.txt"), "site: Weir\ndate: 2026-01-11\nTeal many\n")
	if code, out, stderr := birdcount(t, "compare", dir, "2024/25", "2025/26"); code != 1 || out != "" || !strings.Contains(stderr, "bad.txt") {
		t.Errorf("code %d, %s%s", code, out, stderr)
	}
}
