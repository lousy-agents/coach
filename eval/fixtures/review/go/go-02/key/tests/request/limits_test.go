package request_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// patience is far below the time limits that must not be waited for.
const patience = 5 * time.Second

var binary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "nightshift-request-")
	if err != nil {
		println(err.Error())
		os.Exit(1)
	}
	binary = filepath.Join(dir, "nightshift")
	code := 1
	if out, err := exec.Command("go", "build", "-o", binary, "example.com/nightshift/cmd/nightshift").CombinedOutput(); err != nil {
		println(string(out))
	} else {
		code = m.Run()
	}
	if err := os.RemoveAll(dir); err != nil {
		println(err.Error())
	}
	os.Exit(code)
}

type night struct {
	t       *testing.T
	jobs    string
	journal string
	cmd     *exec.Cmd
	stdout  bytes.Buffer
	stderr  bytes.Buffer
}

// prepare writes the jobs file and the command that runs it with a journal.
func prepare(t *testing.T, jobs []string, flags ...string) *night {
	t.Helper()
	dir := t.TempDir()
	n := &night{t: t, jobs: filepath.Join(dir, "jobs"), journal: filepath.Join(dir, "journal")}
	if err := os.WriteFile(n.jobs, []byte(strings.Join(jobs, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), patience)
	t.Cleanup(cancel)
	args := append([]string{"run", "--journal", n.journal}, flags...)
	n.cmd = exec.CommandContext(ctx, binary, append(args, n.jobs)...)
	n.cmd.Stdout, n.cmd.Stderr = &n.stdout, &n.stderr
	n.cmd.WaitDelay = time.Second
	return n
}

func (n *night) run() int {
	n.t.Helper()
	if err := n.cmd.Start(); err != nil {
		n.t.Fatal(err)
	}
	return n.wait()
}

func (n *night) wait() int {
	n.t.Helper()
	err := n.cmd.Wait()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		n.t.Fatal(err)
	}
	code := n.cmd.ProcessState.ExitCode()
	if code < 0 {
		n.t.Fatalf("still running after %s; stdout %q", patience, n.stdout.String())
	}
	return code
}

func (n *night) lines() []string {
	return strings.Split(strings.TrimSuffix(n.stdout.String(), "\n"), "\n")
}

// outcomes reads the journal as "job outcome" pairs.
func (n *night) outcomes() []string {
	n.t.Helper()
	content, err := os.ReadFile(n.journal)
	if err != nil {
		n.t.Errorf("journal: %v; stderr %q", err, n.stderr.String())
		return nil
	}
	var pairs []string
	for line := range strings.Lines(string(content)) {
		var entry struct{ Job, Outcome string }
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			n.t.Errorf("journal line %q: %v", line, err)
		}
		pairs = append(pairs, entry.Job+" "+entry.Outcome)
	}
	return pairs
}

func (n *night) expect(gotCode, code int, stdout, journal []string) {
	n.t.Helper()
	if gotCode != code {
		n.t.Errorf("exit %d, want %d; stderr %q", gotCode, code, n.stderr.String())
	}
	if got := n.lines(); !slices.Equal(got, stdout) {
		n.t.Errorf("stdout %q, want %q", got, stdout)
	}
	if got := n.outcomes(); !slices.Equal(got, journal) {
		n.t.Errorf("journal %q, want %q", got, journal)
	}
}

func TestAJobThatNeverExitsIsStoppedAndTheNextOneRuns(t *testing.T) {
	n := prepare(t, []string{"stuck: sleep 60", "next: true"}, "--timeout", "500ms")
	n.expect(n.run(), 1, []string{"stuck: timeout", "next: ok"}, []string{"stuck timeout", "next ok"})
}

func TestTheTimeLimitIsForEachJob(t *testing.T) {
	n := prepare(t, []string{"a: sleep 0.6", "b: sleep 0.6", "c: sleep 0.6"}, "--timeout", "1500ms")
	n.expect(n.run(), 0, []string{"a: ok", "b: ok", "c: ok"}, []string{"a ok", "b ok", "c ok"})
}

func TestAStoppedProgramDoesNotGoOn(t *testing.T) {
	witness := filepath.Join(t.TempDir(), "witness")
	n := prepare(t, []string{`slow: sh -c "sleep 1.2; touch '` + witness + `'"`}, "--timeout", "300ms")
	n.expect(n.run(), 1, []string{"slow: timeout"}, []string{"slow timeout"})
	time.Sleep(1300 * time.Millisecond)
	if _, err := os.Stat(witness); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the program went on after its time limit: %v", err)
	}
}

func TestEndlessOutputIsStoppedBeforeTheTimeout(t *testing.T) {
	n := prepare(t, []string{"chatty: yes", "next: true"}, "--timeout", "1m", "--max-output", "5000")
	n.expect(n.run(), 1, []string{"chatty: overrun", "next: ok"}, []string{"chatty overrun", "next ok"})
}

func TestAProgramThatHangsAfterTooMuchOutputIsStopped(t *testing.T) {
	n := prepare(t, []string{`a: sh -c "printf 123456; exec sleep 60"`}, "--timeout", "1m", "--max-output", "5")
	n.expect(n.run(), 1, []string{"a: overrun"}, []string{"a overrun"})
}

func TestTheLimitsHaveDefaults(t *testing.T) {
	n := prepare(t, []string{"exact: head -c 1048576 /dev/zero", "chatty: yes"})
	n.expect(n.run(), 1, []string{"exact: ok", "chatty: overrun"}, []string{"exact ok", "chatty overrun"})
}

func TestOutputOfExactlyTheLimitIsAccepted(t *testing.T) {
	n := prepare(t, []string{
		"exact: head -c 100000 /dev/zero",
		"over: head -c 100001 /dev/zero",
		`both: sh -c "head -c 60000 /dev/zero; head -c 40000 /dev/zero >&2"`,
		`both-over: sh -c "head -c 60000 /dev/zero; head -c 40001 /dev/zero >&2"`,
	}, "--max-output", "100000")
	n.expect(n.run(), 1,
		[]string{"exact: ok", "over: overrun", "both: ok", "both-over: overrun"},
		[]string{"exact ok", "over overrun", "both ok", "both-over overrun"})
}

func TestTheOutcomesAreToldApart(t *testing.T) {
	n := prepare(t, []string{
		`bad: sh -c "exit 3"`, "stuck: sleep 60", "chatty: yes", "absent: /no/such/program", "good: true",
	}, "--timeout", "700ms", "--max-output", "1000")
	code := n.run()
	if code != 1 {
		t.Errorf("exit %d", code)
	}
	lines := n.lines()
	want := []string{"bad: failed (exit 3)", "stuck: timeout", "chatty: overrun", "absent: not-started", "good: ok"}
	if len(lines) != len(want) {
		t.Fatalf("stdout %q, want %q", lines, want)
	}
	for i, line := range lines {
		if line != want[i] && !(i == 3 && strings.HasPrefix(line, want[i])) {
			t.Errorf("line %q, want %q", line, want[i])
		}
	}
	if got := n.outcomes(); !slices.Equal(got, []string{"bad failed", "stuck timeout", "chatty overrun", "absent not-started", "good ok"}) {
		t.Errorf("journal %q", got)
	}
}

func TestACancelledRunIsNotATimeout(t *testing.T) {
	for name, signal := range map[string]os.Signal{"SIGINT": os.Interrupt, "SIGTERM": syscall.SIGTERM} {
		t.Run(name, func(t *testing.T) {
			ready := filepath.Join(t.TempDir(), "ready")
			n := prepare(t, []string{"first: true", `stuck: sh -c "touch '` + ready + `'; exec sleep 60"`, "never: true"}, "--timeout", "1m")
			if err := n.cmd.Start(); err != nil {
				t.Fatal(err)
			}
			for deadline := time.Now().Add(patience / 2); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
				if _, err := os.Stat(ready); err == nil {
					break
				}
			}
			if err := n.cmd.Process.Signal(signal); err != nil && !errors.Is(err, os.ErrProcessDone) {
				t.Fatal(err)
			}
			n.expect(n.wait(), 3, []string{"first: ok", "stuck: cancelled"}, []string{"first ok", "stuck cancelled"})
		})
	}
}

func TestWrongLimitsRunNothing(t *testing.T) {
	for _, flags := range [][]string{
		{"--timeout", "0s"}, {"--timeout", "-1s"}, {"--timeout", "soon"},
		{"--max-output", "0"}, {"--max-output", "-1"}, {"--max-output", "lots"},
	} {
		witness := filepath.Join(t.TempDir(), "witness")
		n := prepare(t, []string{"a: touch " + witness}, flags...)
		if code := n.run(); code != 2 || n.stdout.Len() != 0 || n.stderr.Len() == 0 {
			t.Errorf("%q: exit %d, stdout %q, stderr %q", flags, code, n.stdout.String(), n.stderr.String())
		}
		if _, err := os.Stat(witness); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%q: the job ran", flags)
		}
	}
}

func TestWithoutTheFlagThereIsNoJournal(t *testing.T) {
	dir := t.TempDir()
	jobs := filepath.Join(dir, "jobs")
	if err := os.WriteFile(jobs, []byte("a: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binary, "run", "--timeout", "2s", jobs)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil || string(out) != "a: ok\n" {
		t.Errorf("output %q, %v", out, err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Errorf("files %v, %v", entries, err)
	}
}
