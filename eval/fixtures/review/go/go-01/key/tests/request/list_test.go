package request_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"
)

var binary string

func TestMain(m *testing.M) {
	os.Exit(buildAndTest(m))
}

func buildAndTest(m *testing.M) int {
	dir, err := os.MkdirTemp("", "stockroom-request-")
	if err != nil {
		println(err.Error())
		return 1
	}
	defer os.RemoveAll(dir)
	binary = filepath.Join(dir, "stockroom")
	if out, err := exec.Command("go", "build", "-o", binary, "example.com/stockroom/cmd/stockroom").CombinedOutput(); err != nil {
		println(string(out))
		return 1
	}
	return m.Run()
}

type object struct {
	Key  string `json:"key"`
	Size int64  `json:"size"`
}

type page struct {
	Objects []object `json:"objects"`
	Next    string   `json:"next"`
}

// bucket serves pages by cursor and records the cursors asked for.
type bucket struct {
	*httptest.Server
	mu    sync.Mutex
	asked []string
}

func serve(t *testing.T, pages map[string]page) *bucket {
	t.Helper()
	b := &bucket{}
	b.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cursor := r.URL.Query().Get("cursor")
		b.mu.Lock()
		b.asked = append(b.asked, cursor)
		b.mu.Unlock()
		p, ok := pages[cursor]
		if r.URL.Path != "/b/photos/o" || !ok {
			http.Error(w, "unexpected request "+r.URL.String(), http.StatusBadRequest)
			return
		}
		if err := json.NewEncoder(w).Encode(p); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(b.Close)
	return b
}

func (b *bucket) cursors() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Clone(b.asked)
}

type result struct {
	code           int
	stdout, stderr string
}

func stockroom(t *testing.T, server string, args ...string) result {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Env = append(os.Environ(), "STOCKROOM_URL="+server, "STOCKROOM_TOKEN=")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("%q did not end", args)
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatal(err)
	}
	return result{cmd.ProcessState.ExitCode(), stdout.String(), stderr.String()}
}

func expect(t *testing.T, got result, code int, stdout string) {
	t.Helper()
	if got.code != code || got.stdout != stdout {
		t.Errorf("exit %d, stdout %q; want exit %d, stdout %q\nstderr: %s", got.code, got.stdout, code, stdout, got.stderr)
	}
	if code != 0 && got.stderr == "" {
		t.Error("a failure without a message on stderr")
	}
}

// mixed holds five objects over four pages, one of them empty.
func mixed() map[string]page {
	return map[string]page{
		"":         {Objects: []object{{"src/z.go", 10}, {"docs/a.md", 1000}}, Next: "c/2 &x=1"},
		"c/2 &x=1": {Objects: []object{}, Next: "c3"},
		"c3":       {Objects: []object{{"src/a.go", 20}, {"LICENSE", 5}}, Next: "c4"},
		"c4":       {Objects: []object{{"B.GO", 30}}},
	}
}

func TestListFollowsEveryCursorAndSorts(t *testing.T) {
	b := serve(t, mixed())
	expect(t, stockroom(t, b.URL, "list", "photos"), 0,
		"30\tB.GO\n5\tLICENSE\n1000\tdocs/a.md\n20\tsrc/a.go\n10\tsrc/z.go\n")
	if got := b.cursors(); !slices.Equal(got, []string{"", "c/2 &x=1", "c3", "c4"}) {
		t.Errorf("cursors asked for: %q", got)
	}
}

func TestListOfAnEmptyBucket(t *testing.T) {
	b := serve(t, map[string]page{"": {Objects: []object{}}})
	expect(t, stockroom(t, b.URL, "list", "photos"), 0, "")
}

func TestExtKeepsOnlyTheNamedExtensions(t *testing.T) {
	b := serve(t, mixed())
	expect(t, stockroom(t, b.URL, "list", "photos", "--ext", "go"), 0, "30\tB.GO\n20\tsrc/a.go\n10\tsrc/z.go\n")
	expect(t, stockroom(t, b.URL, "list", "--ext", ".md,go", "photos"), 0,
		"30\tB.GO\n1000\tdocs/a.md\n20\tsrc/a.go\n10\tsrc/z.go\n")
	expect(t, stockroom(t, b.URL, "list", "photos", "--ext", "png"), 0, "")
}

func TestLimits(t *testing.T) {
	const goFiles = "30\tB.GO\n20\tsrc/a.go\n10\tsrc/z.go\n"
	b := serve(t, mixed())
	for name, tc := range map[string]struct {
		args   []string
		code   int
		stdout string
	}{
		"exactly the objects":  {[]string{"--ext", "go", "--max-files", "3"}, 0, goFiles},
		"exactly the bytes":    {[]string{"--ext", "go", "--max-bytes", "60"}, 0, goFiles},
		"one byte more":        {[]string{"--ext", "go", "--max-bytes", "59"}, 5, ""},
		"all objects allowed":  {[]string{"--max-files", "5", "--max-bytes", "1065", "--ext", "go,md"}, 0, "30\tB.GO\n1000\tdocs/a.md\n20\tsrc/a.go\n10\tsrc/z.go\n"},
		"zero means unlimited": {[]string{"--ext", "go", "--max-files", "0", "--max-bytes", "0"}, 0, goFiles},
	} {
		t.Run(name, func(t *testing.T) {
			expect(t, stockroom(t, b.URL, append([]string{"list", "photos"}, tc.args...)...), tc.code, tc.stdout)
		})
	}
}

func TestALimitStopsTheListing(t *testing.T) {
	b := serve(t, mixed())
	expect(t, stockroom(t, b.URL, "list", "photos", "--max-bytes", "1"), 5, "")
	if got := b.cursors(); len(got) != 1 {
		t.Errorf("went on reading after the limit: %q", got)
	}
}

func TestACursorSeenTwiceIsAnError(t *testing.T) {
	for name, pages := range map[string]map[string]page{
		"same page": {"": {Objects: []object{{"a", 1}}, Next: "x"}, "x": {Next: "x"}},
		"longer":    {"": {Next: "x"}, "x": {Next: "y"}, "y": {Next: "z"}, "z": {Next: "x"}},
	} {
		t.Run(name, func(t *testing.T) {
			expect(t, stockroom(t, serve(t, pages).URL, "list", "photos"), 1, "")
		})
	}
}

func TestRefusals(t *testing.T) {
	for status, code := range map[int]int{401: 4, 403: 4, 404: 3, 500: 1} {
		for _, late := range []bool{false, true} {
			t.Run(strconv.Itoa(status)+"/late="+strconv.FormatBool(late), func(t *testing.T) {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if late && r.URL.Query().Get("cursor") == "" {
						io.WriteString(w, `{"objects":[{"key":"a","size":1}],"next":"n"}`)
						return
					}
					w.WriteHeader(status)
				}))
				defer srv.Close()
				expect(t, stockroom(t, srv.URL, "list", "photos"), code, "")
			})
		}
	}
}

func TestUsageMistakesSendNothing(t *testing.T) {
	b := serve(t, mixed())
	for _, args := range [][]string{
		{"list"}, {"list", "photos", "more"}, {"list", "photos", "--max-files", "-1"},
		{"list", "photos", "--max-bytes", "-1"}, {"list", "photos", "--ext", "go,"},
	} {
		expect(t, stockroom(t, b.URL, args...), 2, "")
	}
	if got := b.cursors(); len(got) != 0 {
		t.Errorf("requests sent: %q", got)
	}
}
