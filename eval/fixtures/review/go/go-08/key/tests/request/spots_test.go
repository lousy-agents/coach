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
	dir, err := os.MkdirTemp("", "airlog")
	if err != nil {
		panic(err)
	}
	program = filepath.Join(dir, "airlog")
	if out, err := exec.Command("go", "build", "-o", program, "../../cmd/airlog").CombinedOutput(); err != nil {
		panic(string(out))
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

const (
	songs = "id,title,artist,length\nS1,Blue Sky,Larks,20:00\nS2,Rain,Dora,25:30\nS3,Snow,Larks,10:00\nS4,Wind,Emil,14:00\n"
	// At 14 o'clock both campaigns are due, at 15 o'clock only the bakery.
	campaigns = "id,title,length,plays,hours,from,to\n" +
		"bakery,Fresh rolls,0:30,2,14-16,2026-05-01,2026-05-04\n" +
		"florist,Tulips,1:00,1,14-15,2026-05-04,2026-05-31\n" +
		"summer,Ice cream,1:00,5,0-24,2026-06-01,2026-06-30\n"
)

type station struct {
	t   *testing.T
	dir string
}

func newStation(t *testing.T, spots string) station {
	t.Helper()
	s := station{t, t.TempDir()}
	s.write("songs.csv", songs)
	if spots != "" {
		s.write("spots.csv", spots)
	}
	return s
}

func (s station) write(name, text string) {
	s.t.Helper()
	if err := os.WriteFile(filepath.Join(s.dir, name), []byte(text), 0o600); err != nil {
		s.t.Fatal(err)
	}
}

func (s station) run(args ...string) (code int, stdout, stderr string) {
	s.t.Helper()
	cmd := exec.Command(program, append([]string{s.dir}, args...)...)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		s.t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode(), out.String(), errOut.String()
}

func (s station) must(want string, args ...string) {
	s.t.Helper()
	if code, out, stderr := s.run(args...); code != 0 || out != want {
		s.t.Errorf("%q: code %d, %s\ngot\n%s\nwant\n%s", args, code, stderr, out, want)
	}
}

func TestPlansWithSpots(t *testing.T) {
	s := newStation(t, campaigns)
	first := "14:00:00 20:00  S1       Blue Sky, Larks\n" +
		"14:20:00  0:30  ad:bakery Fresh rolls\n" +
		"14:20:30  1:00  ad:florist Tulips\n" +
		"14:21:30 25:30  S2       Rain, Dora\n"
	s.must(first, "plan", "2026-05-04", "14")
	s.must("  0 of  2  bakery   Fresh rolls, 2 missing\n  0 of  1  florist  Tulips, 1 missing\n", "spots", "2026-05-04")
	s.must(first, "record", "2026-05-04", "14")
	s.must("  1 of  2  bakery   Fresh rolls, 1 missing\n  1 of  1  florist  Tulips\n", "spots", "2026-05-04")
	s.must("15:00:00 10:00  S3       Snow, Larks\n15:10:00 14:00  S4       Wind, Emil\n15:24:00  0:30  ad:bakery Fresh rolls\n",
		"record", "2026-05-04", "15")
	s.must("  2 of  2  bakery   Fresh rolls\n  1 of  1  florist  Tulips\n", "spots", "2026-05-04")
	s.must("  0 of  1  florist  Tulips, 1 missing\n", "spots", "2026-05-05")
	_, out, _ := s.run("played", "2026-05-04", "2026-05-04")
	if strings.Count(out, "\n") != 4 || strings.Contains(out, "bakery") || strings.Contains(out, "florist") {
		t.Errorf("played:\n%s", out)
	}
}

func TestWithoutSpots(t *testing.T) {
	s := newStation(t, "")
	s.must("14:00:00 20:00  S1       Blue Sky, Larks\n14:20:00 25:30  S2       Rain, Dora\n14:45:30 14:00  S4       Wind, Emil\n",
		"plan", "2026-05-04", "14")
	s.must("", "spots", "2026-05-04")
}

func TestMistakes(t *testing.T) {
	s := newStation(t, campaigns+"bad,Too long,9:00,1,6-10,2026-05-01,2026-05-02\n")
	for _, args := range [][]string{{"plan", "2026-05-04", "14"}, {"record", "2026-05-04", "14"}, {"spots", "2026-05-04"}} {
		code, out, stderr := s.run(args...)
		if code != 1 || out != "" || !strings.Contains(stderr, "spots.csv") || !strings.Contains(stderr, "line 5") {
			t.Errorf("%q: code %d, %q, %s", args, code, out, stderr)
		}
	}
	s.write("spots.csv", campaigns)
	s.must("  0 of  2  bakery   Fresh rolls, 2 missing\n  0 of  1  florist  Tulips, 1 missing\n", "spots", "2026-05-04")
	if code, out, _ := s.run("record", "2026-05-04", "14"); code != 0 || !strings.Contains(out, "ad:bakery") {
		t.Errorf("record: code %d\n%s", code, out)
	}
	for _, args := range [][]string{{"spots", "today"}, {"spots"}} {
		if code, out, _ := s.run(args...); code != 2 || out != "" {
			t.Errorf("%q: code %d, %q", args, code, out)
		}
	}
}
