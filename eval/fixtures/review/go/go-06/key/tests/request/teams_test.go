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
	dir, err := os.MkdirTemp("", "racebook")
	if err != nil {
		panic(err)
	}
	program = filepath.Join(dir, "racebook")
	if out, err := exec.Command("go", "build", "-o", program, "../../cmd/racebook").CombinedOutput(); err != nil {
		panic(string(out))
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func racebook(t *testing.T, args ...string) (code int, stdout, stderr string) {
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

// race has four runners of the Harriers, two Striders without a woman, two
// Turtles, one of whom did not finish, and a fast guest.
func race(t *testing.T, rules string) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"runners.csv": "bib,name,club,category\n" +
			"1,Ada,Harriers,W40\n2,Ben,Harriers,M\n3,Eve,harriers,W\n4,Max,Harriers,M50\n" +
			"5,Tom,Striders,M\n6,Tim,Striders,M\n" +
			"7,Ina,Turtles,W\n8,Jan,Turtles,M\n" +
			"9,Pol,Police,M\n10,Pia,Police,W\n11,Solo,,W\n",
		"course.txt": "0 start.txt Start\n10 finish.txt Finish\n",
		"start.txt":  "1 09:00:00\n2 09:00:00\n3 09:00:00\n4 09:00:00\n5 09:00:00\n6 09:00:00\n7 09:00:00\n8 09:00:00\n9 09:00:00\n10 09:00:00\n11 09:00:00\n",
		"finish.txt": "9 09:30:00\n10 09:31:00\n2 09:40:00\n5 09:41:00\n6 09:42:00\n7 09:43:00\n4 09:44:00\n1 09:50:00\n3 09:51:00\n11 09:20:00\n",
	}
	if rules != "" {
		files["teams.txt"] = rules
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func squeeze(s string) string {
	var lines []string
	for line := range strings.Lines(s) {
		lines = append(lines, strings.Join(strings.Fields(line), " "))
	}
	return strings.Join(lines, "\n")
}

const rules = "scorers 3\nwomen 1\nguest Police\n"

func TestTeams(t *testing.T) {
	for _, c := range []struct{ name, rules, want string }{
		{"one team", rules, "1 Harriers 2:14:00 Ben (4), Max (8), Ada (9)\n" +
			"no team: Striders, missing women: 1\nno team: Turtles, missing runners: 2"},
		{"several teams", "scorers 2\n", "1 Police 1:01:00 Pol (2), Pia (3)\n2 Striders 1:23:00 Tom (5), Tim (6)\n" +
			"3 Harriers 1:24:00 Ben (4), Max (8)\nno team: Turtles, missing runners: 1"},
	} {
		code, out, stderr := racebook(t, "teams", race(t, c.rules))
		if code != 0 || squeeze(out) != c.want {
			t.Errorf("%s: code %d, %s\n%s", c.name, code, stderr, out)
		}
	}
}

func TestOneClub(t *testing.T) {
	dir := race(t, "scorers 2\n")
	for club, want := range map[string]string{
		"STRIDERS": "2 Striders 1:23:00 Tom (5), Tim (6)",
		"turtles":  "no team: Turtles, missing runners: 1",
	} {
		if code, out, stderr := racebook(t, "teams", "-club", club, dir); code != 0 || squeeze(out) != want {
			t.Errorf("%s: code %d, %s\n%s", club, code, stderr, out)
		}
	}
	dir = race(t, rules)
	for _, club := range []string{"Police", "Nobody"} {
		code, out, stderr := racebook(t, "teams", "-club", club, dir)
		if code != 1 || out != "" || !strings.Contains(stderr, "no finishers who can score") {
			t.Errorf("%s: code %d, %q, %s", club, code, out, stderr)
		}
	}
}

func TestRulesFile(t *testing.T) {
	for name, text := range map[string]string{"missing": "", "wrong": "scorers many\n", "impossible": "scorers 1\nwomen 2\n"} {
		dir := race(t, text)
		code, out, stderr := racebook(t, "teams", dir)
		if code != 1 || out != "" || !strings.Contains(stderr, "teams.txt") {
			t.Errorf("%s: code %d, %q, %s", name, code, out, stderr)
		}
		if code, _, stderr := racebook(t, "results", dir); code != 0 {
			t.Errorf("%s: results: code %d, %s", name, code, stderr)
		}
	}
}
