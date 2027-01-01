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
	dir, err := os.MkdirTemp("", "canteen")
	if err != nil {
		panic(err)
	}
	program = filepath.Join(dir, "canteen")
	if out, err := exec.Command("go", "build", "-o", program, "../../cmd/canteen").CombinedOutput(); err != nil {
		panic(string(out))
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func canteen(t *testing.T, args ...string) (code int, stdout, stderr string) {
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

// kitchen cooks for 20 children, one of whom can't eat the soup.
func kitchen(t *testing.T, more map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "recipes"), 0o750); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"recipes/soup.txt": "Carrot soup\nserves 1\ncontains milk\n300 g carrots\n100 ml milk\n",
		"recipes/rice.txt": "Rice\nserves 10\n1 kg rice\n500 g carrots\n",
		"menu.txt":         "2026-05-04 soup\n2026-05-05 rice\n2026-05-06 soup\n2026-05-08 rice\n",
		"guests.txt":       "class 1a 20\nallergy Mia milk\n",
	}
	for name, text := range more {
		files[name] = text
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestShop(t *testing.T) {
	for _, c := range []struct {
		name     string
		files    map[string]string
		from, to string
		want     string
	}{
		{"without pantry and packs", nil, "2026-05-04", "2026-05-05",
			"6.7 kg carrots (by Mon 2026-05-04)\n1.9 l milk (by Mon 2026-05-04)\n2 kg rice (by Tue 2026-05-05)\n"},
		{"packs", map[string]string{"packs.txt": "5 kg carrots\n1 l milk\n"}, "2026-05-04", "2026-05-04",
			"2 x 5 kg carrots (5.7 kg by Mon 2026-05-04)\n2 x 1 l milk (1.9 l by Mon 2026-05-04)\n"},
		{"pantry", map[string]string{
			"packs.txt":  "5 kg carrots\n",
			"pantry.txt": "10 kg rice\n6 kg carrots\n2 l milk until 2026-05-05\n1 l yoghurt until 2026-05-05\n1 l juice until 2026-05-06\n",
		}, "2026-05-04", "2026-05-06",
			"2 x 5 kg carrots (6.4 kg by Tue 2026-05-05)\n1.9 l milk (by Wed 2026-05-06)\n" +
				"not used: 100 ml milk until 2026-05-05\nnot used: 1 l yoghurt until 2026-05-05\n"},
		{"everything there", map[string]string{"pantry.txt": "2 kg rice until 2026-05-08\n1 kg carrots\n"}, "2026-05-08", "2026-05-08",
			"nothing to buy\n"},
		{"no meals", map[string]string{"pantry.txt": "1 kg rice until 2026-06-01\n"}, "2026-06-01", "2026-06-02",
			"nothing to buy\nnot used: 1 kg rice until 2026-06-01\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := kitchen(t, c.files)
			for range 2 {
				if code, out, stderr := canteen(t, "shop", dir, c.from, c.to); code != 0 || out != c.want {
					t.Errorf("code %d, %s\ngot\n%s\nwant\n%s", code, stderr, out, c.want)
				}
			}
		})
	}
}

func TestMistakes(t *testing.T) {
	for name, text := range map[string]string{
		"pantry.txt": "1 kg rice\n1 l milk until May\n",
		"packs.txt":  "1 kg rice\n\nsome milk\n",
	} {
		line := map[string]string{"pantry.txt": "line 2", "packs.txt": "line 3"}[name]
		code, out, stderr := canteen(t, "shop", kitchen(t, map[string]string{name: text}), "2026-05-04", "2026-05-05")
		if code != 1 || out != "" || !strings.Contains(stderr, name) || !strings.Contains(stderr, line) {
			t.Errorf("%s: code %d, %q, %s", name, code, out, stderr)
		}
	}
	dir := kitchen(t, nil)
	if code, _, stderr := canteen(t, "shop", dir, "2026-05-04", "2026-05-04"); code != 0 {
		t.Errorf("code %d, %s", code, stderr)
	}
	for _, dates := range [][]string{{"2026-05-05", "2026-05-04"}, {"today", "2026-05-04"}, {"2026-05-04"}} {
		if code, out, _ := canteen(t, append([]string{"shop", dir}, dates...)...); code != 2 || out != "" {
			t.Errorf("%q: code %d, %q", dates, code, out)
		}
	}
}
