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
	dir, err := os.MkdirTemp("", "kilnbook")
	if err != nil {
		panic(err)
	}
	program = filepath.Join(dir, "kilnbook")
	if out, err := exec.Command("go", "build", "-o", program, "../../cmd/kilnbook").CombinedOutput(); err != nil {
		panic(string(out))
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

type studio struct {
	t   *testing.T
	dir string
}

func newStudio(t *testing.T, kiln string) studio {
	t.Helper()
	s := studio{t, t.TempDir()}
	s.write("members.txt", "sam staff\nada\nben\n")
	if kiln != "" {
		s.write("kiln.txt", kiln)
	}
	return s
}

func (s studio) write(name, text string) {
	s.t.Helper()
	if err := os.WriteFile(filepath.Join(s.dir, name), []byte(text), 0o600); err != nil {
		s.t.Fatal(err)
	}
}

func (s studio) run(args ...string) (code int, stdout, stderr string) {
	s.t.Helper()
	cmd := exec.Command(program, append([]string{"-studio", s.dir, "-as"}, args...)...)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		s.t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode(), out.String(), errOut.String()
}

func (s studio) must(want string, args ...string) {
	s.t.Helper()
	if code, out, stderr := s.run(args...); code != 0 || out != want {
		s.t.Errorf("%q: code %d, %s\ngot\n%s\nwant\n%s", args, code, stderr, out, want)
	}
}

// stages returns the stages of all pieces in the order of their numbers.
func (s studio) stages() string {
	s.t.Helper()
	_, out, _ := s.run("sam", "list", "all")
	var all []string
	for line := range strings.Lines(out) {
		all = append(all, strings.Fields(line)[1])
	}
	return strings.Join(all, " ")
}

func TestPlanAndStart(t *testing.T) {
	s := newStudio(t, "20x20x20\n20x20x30\n20x20x30\n")
	s.must("1\n", "ada", "add", "bowl", "18x18x10")
	s.must("2\n", "ben", "add", "jug", "18x18x28")
	s.must("3\n", "ada", "add", "tall vase", "10x10x40")
	plan := "shelf 1, 20x20x20: 1 bowl (ada)\nshelf 2, 20x20x30: 2 jug (ben)\nshelf 3, 20x20x30: empty\nno room: 3 tall vase (ada)\n"
	s.must(plan, "sam", "fire", "bisqued")
	if got := s.stages(); got != "raw raw raw" {
		t.Errorf("the plan changed the pieces: %s", got)
	}
	s.must(plan+"pieces now bisqued: 2\n", "sam", "fire", "bisqued", "start")
	if got := s.stages(); got != "bisqued bisqued raw" {
		t.Errorf("after the firing: %s", got)
	}

	code, out, stderr := s.run("sam", "fire", "bisqued", "start")
	if code != 1 || out != "" || stderr == "" {
		t.Errorf("nothing fits: code %d, %q, %q", code, out, stderr)
	}
	if got := s.stages(); got != "bisqued bisqued raw" {
		t.Errorf("after the refused firing: %s", got)
	}
}

func TestSecondFiring(t *testing.T) {
	s := newStudio(t, "40x50x20\n")
	s.must("1\n", "ada", "add", "bowl", "10x10x10")
	s.must("2\n", "ben", "add", "cup", "8x8x10")
	for _, number := range []string{"2", "1"} {
		s.must("", "sam", "move", number, "bisqued")
	}
	s.must("nothing to fire\n", "sam", "fire", "finished")
	s.must("", "ada", "move", "1", "glazed")
	s.must("shelf 1, 40x50x20: 1 bowl (ada)\npieces now finished: 1\n", "sam", "fire", "finished", "start")
	if got := s.stages(); got != "finished bisqued" {
		t.Errorf("got %s", got)
	}
}

func TestNothingToFire(t *testing.T) {
	s := newStudio(t, "")
	s.must("nothing to fire\n", "sam", "fire", "bisqued")
	s.must("nothing to fire\n", "sam", "fire", "finished", "start")
}

func TestExitCodes(t *testing.T) {
	s := newStudio(t, "40x50x20\n")
	s.must("1\n", "ada", "add", "bowl", "10x10x10")
	s.must("shelf 1, 40x50x20: 1 bowl (ada)\n", "sam", "fire", "bisqued")
	for _, c := range []struct {
		code int
		args []string
	}{
		{3, []string{"ada", "fire", "bisqued"}},
		{3, []string{"ada", "fire", "bisqued", "start"}},
		{2, []string{"sam", "fire"}},
		{2, []string{"sam", "fire", "glazed"}},
		{2, []string{"sam", "fire", "hot"}},
		{2, []string{"sam", "fire", "bisqued", "now"}},
	} {
		if code, out, _ := s.run(c.args...); code != c.code || out != "" {
			t.Errorf("%q: code %d, want %d, %q", c.args, code, c.code, out)
		}
	}
	if got := s.stages(); got != "raw" {
		t.Errorf("got %s", got)
	}
}
