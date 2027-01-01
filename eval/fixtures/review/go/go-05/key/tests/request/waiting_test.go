package request

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

var program string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "clinicd")
	if err != nil {
		panic(err)
	}
	program = filepath.Join(dir, "clinicd")
	if out, err := exec.Command("go", "build", "-o", program, "../../cmd/clinicd").CombinedOutput(); err != nil {
		panic(string(out))
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

const config = `{"zone": "UTC",
 "doctors": [
  {"name": "lee", "weekdays": ["Monday","Tuesday","Wednesday","Thursday","Friday","Saturday","Sunday"], "opens": "00:00", "closes": "12:00"},
  {"name": "roy", "weekdays": ["Monday","Tuesday","Wednesday","Thursday","Friday","Saturday","Sunday"], "opens": "00:00", "closes": "12:00"}],
 "people": [
  {"name": "ada", "role": "patient", "token": "token-ada"},
  {"name": "ben", "role": "patient", "token": "token-ben"},
  {"name": "eve", "role": "patient", "token": "token-eve"},
  {"name": "lee", "role": "doctor", "token": "token-lee"},
  {"name": "roy", "role": "doctor", "token": "token-roy"},
  {"name": "sam", "role": "desk", "token": "token-sam"}]}`

type clinic struct {
	t        *testing.T
	dir, url string
	process  *exec.Cmd
}

func newClinic(t *testing.T) *clinic {
	t.Helper()
	c := &clinic{t: t, dir: t.TempDir()}
	if err := os.WriteFile(filepath.Join(c.dir, "clinic.json"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	c.start()
	t.Cleanup(c.stop)
	return c
}

func (c *clinic) start() {
	c.t.Helper()
	c.process = exec.Command(program, "-listen", "127.0.0.1:0")
	c.process.Dir = c.dir
	out, err := c.process.StdoutPipe()
	if err != nil {
		c.t.Fatal(err)
	}
	if err := c.process.Start(); err != nil {
		c.t.Fatal(err)
	}
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		c.t.Fatal(err)
	}
	c.url = strings.TrimSpace(strings.TrimPrefix(line, "listening on "))
}

func (c *clinic) stop() {
	_ = c.process.Process.Signal(os.Interrupt)
	_ = c.process.Wait()
}

type object = map[string]any

// call sends a request and returns the status and the decoded answer.
func (c *clinic) call(name, method, path string, body any) (int, any) {
	c.t.Helper()
	var content bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&content).Encode(body); err != nil {
			c.t.Fatal(err)
		}
	}
	r, err := http.NewRequestWithContext(c.t.Context(), method, c.url+path, &content)
	if err != nil {
		c.t.Fatal(err)
	}
	if name != "" {
		r.Header.Set("Authorization", "Bearer token-"+name)
	}
	client := http.Client{Timeout: 5 * time.Second}
	response, err := client.Do(r)
	if err != nil {
		c.t.Fatal(err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	var answer any
	_ = json.Unmarshal(data, &answer)
	return response.StatusCode, answer
}

func (c *clinic) list(name, path string) []any {
	c.t.Helper()
	status, answer := c.call(name, "GET", path, nil)
	all, ok := answer.([]any)
	if status != http.StatusOK || !ok {
		c.t.Fatalf("GET %s for %s: %d %v", path, name, status, answer)
	}
	return all
}

// make posts an object and returns the path of the new one.
func (c *clinic) make(name, path string, body object) string {
	c.t.Helper()
	status, answer := c.call(name, "POST", path, body)
	made, ok := answer.(object)
	if status != http.StatusCreated || !ok {
		c.t.Fatalf("POST %s %v for %s: %d %v", path, body, name, status, answer)
	}
	id, ok := made["id"].(float64)
	if !ok {
		c.t.Fatalf("no id: %v", made)
	}
	return path + "/" + strconv.Itoa(int(id))
}

func (c *clinic) want(status int, name, method, path string, body any) {
	c.t.Helper()
	if got, answer := c.call(name, method, path, body); got != status {
		c.t.Errorf("%s %s %v for %q: %d %v, want %d", method, path, body, name, got, answer, status)
	}
}

func day(n int) string {
	return time.Now().UTC().AddDate(0, 0, n).Format(time.DateOnly)
}

func wish(from, to int) object {
	return object{"doctor": "lee", "from": day(from), "to": day(to)}
}

func slot(n int, clock string) object {
	return object{"doctor": "lee", "start": day(n) + "T" + clock + ":00Z"}
}

func TestJoinLookLeave(t *testing.T) {
	c := newClinic(t)
	first := c.make("ada", "/waiting", wish(5, 9))
	second := c.make("sam", "/waiting", object{"patient": "ben", "doctor": "lee", "from": day(5), "to": day(5)})
	c.make("eve", "/waiting", object{"doctor": "roy", "from": day(5), "to": day(5)})

	mine := c.list("ben", "/waiting")
	id, _ := strconv.Atoi(strings.TrimPrefix(second, "/waiting/"))
	want := object{"id": float64(id), "patient": "ben", "doctor": "lee", "from": day(5), "to": day(5), "position": 2.0}
	if len(mine) != 1 || !reflect.DeepEqual(mine[0], want) {
		t.Errorf("got %v, want %v", mine, want)
	}
	for name, n := range map[string]int{"ada": 1, "lee": 2, "roy": 1, "sam": 3} {
		if got := c.list(name, "/waiting"); len(got) != n {
			t.Errorf("%s sees %v, want %d places", name, got, n)
		}
	}

	c.want(http.StatusNotFound, "ben", "DELETE", first, nil)
	c.want(http.StatusNotFound, "ada", "DELETE", "/waiting/999", nil)
	c.want(http.StatusNotFound, "ada", "DELETE", "/waiting/x", nil)
	c.want(http.StatusForbidden, "lee", "DELETE", first, nil)
	c.want(http.StatusNoContent, "ada", "DELETE", first, nil)
	c.want(http.StatusNoContent, "sam", "DELETE", second, nil)
	if got := c.list("sam", "/waiting"); len(got) != 1 {
		t.Errorf("left: %v", got)
	}
}

func TestRefused(t *testing.T) {
	c := newClinic(t)
	c.make("ada", "/waiting", wish(5, 9))
	c.want(http.StatusConflict, "ada", "POST", "/waiting", wish(9, 12))
	c.want(http.StatusBadRequest, "ada", "POST", "/waiting", wish(12, 11))
	c.want(http.StatusBadRequest, "ada", "POST", "/waiting", object{"doctor": "lee", "from": "soon", "to": day(2)})
	c.want(http.StatusBadRequest, "ada", "POST", "/waiting", object{"doctor": "nobody", "from": day(1), "to": day(2)})
	c.want(http.StatusUnauthorized, "", "GET", "/waiting", nil)
	c.want(http.StatusUnauthorized, "", "POST", "/waiting", wish(1, 2))
	c.want(http.StatusUnauthorized, "", "DELETE", "/waiting/1", nil)
}

func TestCancelledAppointment(t *testing.T) {
	c := newClinic(t)
	given := c.make("ada", "/appointments", slot(7, "09:30"))
	c.make("ben", "/appointments", object{"doctor": "roy", "start": day(7) + "T09:30:00Z"})
	c.make("ada", "/waiting", wish(5, 9)) // had it
	c.make("ben", "/waiting", wish(5, 9)) // has no time then
	c.make("sam", "/waiting", object{"patient": "zoe", "doctor": "lee", "from": day(8), "to": day(9)})
	c.make("eve", "/waiting", wish(7, 7))
	c.make("sam", "/waiting", object{"patient": "kim", "doctor": "lee", "from": day(6), "to": day(8)})

	c.stop()
	c.start()
	c.want(http.StatusNoContent, "ada", "DELETE", given, nil)

	got := c.list("eve", "/appointments")
	if len(got) != 1 {
		t.Fatalf("eve has %v", got)
	}
	a, _ := got[0].(object)
	start, err := time.Parse(time.RFC3339, a["start"].(string))
	if err != nil || start.UTC().Format("2006-01-02 15:04") != day(7)+" 09:30" || a["doctor"] != "lee" || a["from_waiting_list"] != true {
		t.Errorf("got %v", a)
	}
	if got := c.list("eve", "/waiting"); len(got) != 0 {
		t.Errorf("eve still waits: %v", got)
	}
	if got := c.list("sam", "/waiting"); len(got) != 4 {
		t.Errorf("still waiting: %v", got)
	}
	if got := c.list("sam", "/appointments"); len(got) != 2 {
		t.Errorf("appointments: %v", got)
	}
}

func TestTooLateToFill(t *testing.T) {
	c := newClinic(t)
	late := c.make("ada", "/appointments", slot(1, "00:00"))
	c.make("ben", "/waiting", wish(0, 3))
	c.want(http.StatusNoContent, "sam", "DELETE", late, nil)
	if got := c.list("sam", "/appointments"); len(got) != 0 {
		t.Errorf("appointments: %v", got)
	}
	if got := c.list("ben", "/waiting"); len(got) != 1 {
		t.Errorf("waiting: %v", got)
	}
}
