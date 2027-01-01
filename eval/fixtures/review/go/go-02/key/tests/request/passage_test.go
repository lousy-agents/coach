package request

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

var program, tables string

// tides is low at 0 and 12 o'clock and high at 6 and 18 o'clock.
const tides = `2026-02-28 18:00 H 5.00
2026-03-01 00:00 L 1.00
2026-03-01 06:00 H 5.00
2026-03-01 12:00 L 1.00
2026-03-01 18:00 H 5.00
2026-03-02 00:00 L 1.00
2026-03-02 06:00 H 5.00
2026-03-02 12:00 L 1.00
`

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "tidebook")
	if err != nil {
		panic(err)
	}
	program = filepath.Join(dir, "tidebook")
	if out, err := exec.Command("go", "build", "-o", program, "../../cmd/tidebook").CombinedOutput(); err != nil {
		panic(string(out))
	}
	tables = filepath.Join(dir, "tables")
	if err := os.Mkdir(tables, 0o700); err != nil {
		panic(err)
	}
	for name, text := range map[string]string{
		"haliguen": "name: Port Haliguen\nsill: 0.7\n" + tides,
		"palais":   "name: Le Palais\nsill: 0.7\n" + tides,
		"wall":     "name: The Wall\nsill: 4.5\n" + tides,
		"roads":    "name: The Roads\n2020-01-01 00:00 L 1\n2020-01-01 06:00 H 5\n",
	} {
		if err := os.WriteFile(filepath.Join(tables, name+".tide"), []byte(text), 0o600); err != nil {
			panic(err)
		}
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func passage(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	cmd := exec.Command(program, append([]string{"-tables", tables, "passage"}, args...)...)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode(), out.String(), errOut.String()
}

func TestPassages(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{"both harbours have a sill", []string{"haliguen", "palais", "2026-03-01", "2h", "2"},
			"Port Haliguen to Le Palais, 2026-03-01, 2h00m under way, draught 2.00 m\n" +
				"leave 03:00 to 07:00, arrive 05:00 to 09:00\n" +
				"leave 15:00 to 19:00, arrive 17:00 to 21:00\n"},
		{"arrival on the next day", []string{"roads", "palais", "2026-03-01", "5h", "2"},
			"The Roads to Le Palais, 2026-03-01, 5h00m under way, draught 2.00 m\n" +
				"leave 00:00 to 04:00, arrive 05:00 to 09:00\n" +
				"leave 10:00 to 16:00, arrive 15:00 to 21:00\n" +
				"leave 22:00 to 00:00+1, arrive 03:00+1 to 05:00+1\n"},
		{"only the departure has a sill", []string{"haliguen", "roads", "2026-03-01", "30m", "2"},
			"Port Haliguen to The Roads, 2026-03-01, 30m under way, draught 2.00 m\n" +
				"leave 03:00 to 09:00, arrive 03:30 to 09:30\n" +
				"leave 15:00 to 21:00, arrive 15:30 to 21:30\n"},
		{"never deep enough", []string{"wall", "palais", "2026-03-01", "3h30m", "1.8"},
			"The Wall to Le Palais, 2026-03-01, 3h30m under way, draught 1.80 m\nno time to leave on this day\n"},
		{"without any sill", []string{"roads", "roads", "2026-03-01", "168h", "20"},
			"The Roads to The Roads, 2026-03-01, 168h00m under way, draught 20.00 m\n" +
				"leave 00:00 to 00:00+1, arrive 00:00+7 to 00:00+8\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if code, out, stderr := passage(t, c.args...); code != 0 || out != c.want {
				t.Errorf("code %d, %s\ngot\n%s\nwant\n%s", code, stderr, out, c.want)
			}
		})
	}
}

func TestPassageErrors(t *testing.T) {
	if code, _, stderr := passage(t, "haliguen", "palais", "2026-03-01", "2h", "2"); code != 0 {
		t.Fatalf("code %d: %s", code, stderr)
	}
	for _, c := range []struct {
		code int
		args []string
	}{
		{2, []string{"haliguen", "palais", "2026-03-01", "soon", "2"}},
		{2, []string{"haliguen", "palais", "2026-03-01", "0m", "2"}},
		{2, []string{"haliguen", "palais", "2026-03-01", "-1h", "2"}},
		{2, []string{"haliguen", "palais", "2026-03-01", "90s", "2"}},
		{2, []string{"haliguen", "palais", "2026-03-01", "169h", "2"}},
		{2, []string{"haliguen", "palais", "2026-03-01", "2h", "0"}},
		{2, []string{"haliguen", "palais", "2026-03-01", "2h", "21"}},
		{2, []string{"haliguen", "palais", "2026-03-01", "2h", "NaN"}},
		{2, []string{"haliguen", "palais", "2026-03-01", "2h", "deep"}},
		{1, []string{"haliguen", "nowhere", "2026-03-01", "2h", "2"}},
		{1, []string{"haliguen", "palais", "2026-03-01", "13h", "2"}},
		{1, []string{"haliguen", "palais", "2026-04-01", "2h", "2"}},
	} {
		if code, out, stderr := passage(t, c.args...); code != c.code || out != "" || stderr == "" {
			t.Errorf("%q: code %d, want %d, stdout %q, stderr %q", c.args, code, c.code, out, stderr)
		}
	}
}
