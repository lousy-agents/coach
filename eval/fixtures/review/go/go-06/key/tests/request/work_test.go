package request_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"example.com/switchyard/internal/app"
	"example.com/switchyard/internal/domain"
)

var command string

func TestMain(m *testing.M) {
	os.Exit(build(m))
}

func build(m *testing.M) int {
	dir, err := os.MkdirTemp("", "switchyard")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	command = filepath.Join(dir, "switchyard")
	if out, err := exec.Command("go", "build", "-o", command, "example.com/switchyard/cmd/switchyard").CombinedOutput(); err != nil {
		panic(string(out))
	}
	return m.Run()
}

type yard struct {
	t   *testing.T
	dir string
}

func newYard(t *testing.T) yard { return yard{t: t, dir: t.TempDir()} }

func (y yard) path(name string) string { return filepath.Join(y.dir, name) }

func (y yard) write(name, text string, mode os.FileMode) string {
	y.t.Helper()
	if err := os.WriteFile(y.path(name), []byte(text), mode); err != nil {
		y.t.Fatal(err)
	}
	return y.path(name)
}

func (y yard) tool(body string) string {
	return y.write("tool", "#!/bin/sh\n"+body+"\n", 0o755)
}

func (y yard) call(want int, args ...string) string {
	y.t.Helper()
	ctx, cancel := context.WithTimeout(y.t.Context(), 8*time.Second)
	defer cancel()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		y.t.Fatal(err)
	}
	if got := cmd.ProcessState.ExitCode(); got != want {
		y.t.Fatalf("switchyard %s: exit %d, want %d\n%s", args[0], got, want, stderr.String())
	}
	return stdout.String()
}

func (y yard) add(name string) {
	y.t.Helper()
	y.write(name, "pixels of "+name, 0o600)
	y.call(0, "add", "--state", y.path("jobs.json"), y.path(name), y.path(name+".webp"))
}

func (y yard) workArgs(more ...string) []string {
	return append([]string{"work", "--state", y.path("jobs.json"), "--tool", y.path("tool"),
		"--poll", "10ms", "--retry-delay", "5ms"}, more...)
}

// job returns the fields id, state, attempts, source, target, error.
func (y yard) job(index int) []string {
	y.t.Helper()
	lines := strings.Split(y.call(0, "list", "--state", y.path("jobs.json")), "\n")
	fields := strings.Split(lines[index], "\t")
	if len(fields) != 6 {
		y.t.Fatalf("list line %q", lines[index])
	}
	return fields
}

func (y yard) start(args ...string) *exec.Cmd {
	y.t.Helper()
	cmd := exec.Command(command, args...)
	if err := cmd.Start(); err != nil {
		y.t.Fatal(err)
	}
	return cmd
}

func (y yard) waitClaimed(cmd *exec.Cmd) {
	y.t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for y.job(0)[1] != "claimed" {
		if time.Now().After(deadline) {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			y.t.Fatal("the worker did not claim the job")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestWorkConvertsOldestFirst(t *testing.T) {
	y := newYard(t)
	y.tool(`echo "$1" >> "` + y.path("order") + `"; cp "$1" "$2"`)
	names := []string{"c.png", "a.png", "b.png"}
	for _, name := range names {
		y.add(name)
	}
	y.call(0, y.workArgs("--until-empty")...)
	var want strings.Builder
	for i, name := range names {
		want.WriteString(y.path(name) + "\n")
		if job := y.job(i); job[1] != "done" || job[2] != "1" {
			t.Errorf("job = %q, want done after one attempt", job)
		}
		got, err := os.ReadFile(y.path(name + ".webp"))
		if err != nil || string(got) != "pixels of "+name {
			t.Errorf("target of %s: %q, %v", name, got, err)
		}
	}
	order, err := os.ReadFile(y.path("order"))
	if err != nil || string(order) != want.String() {
		t.Errorf("order = %q, %v, want %q", order, err, want.String())
	}
}

func TestFailedJobIsTriedAgainThenDead(t *testing.T) {
	y := newYard(t)
	y.tool(`echo x >> "` + y.path("tries") + `"; echo bad header >&2; exit 4`)
	y.add("a.png")
	y.call(0, y.workArgs("--until-empty", "--max-attempts", "3")...)
	if job := y.job(0); job[1] != "dead" || job[2] != "3" || !strings.Contains(job[5], "bad header") {
		t.Errorf("job = %q, want dead after 3 attempts", job)
	}
	if tries, err := os.ReadFile(y.path("tries")); err != nil || len(tries) != 6 {
		t.Errorf("tries = %q, %v, want 3", tries, err)
	}
}

func TestJobThatFailsOnceIsDoneInTheEnd(t *testing.T) {
	y := newYard(t)
	y.tool(`if mkdir "` + y.path("first") + `" 2>/dev/null; then exit 1; fi; cp "$1" "$2"`)
	y.add("a.png")
	y.add("b.png")
	y.call(0, y.workArgs("--until-empty")...)
	if job := y.job(0); job[1] != "done" || job[2] != "2" {
		t.Errorf("job = %q, want done after 2 attempts", job)
	}
	if job := y.job(1); job[1] != "done" {
		t.Errorf("the job after it = %q, want done", job)
	}
}

func TestShutdownGivesTheJobBack(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		t.Run(sig.String(), func(t *testing.T) {
			y := newYard(t)
			y.tool(`exec sleep 4`)
			y.add("a.png")
			cmd := y.start(y.workArgs("--max-attempts", "1", "--lease", "1h")...)
			y.waitClaimed(cmd)
			begin := time.Now()
			if err := cmd.Process.Signal(sig); err != nil {
				t.Fatal(err)
			}
			if err := cmd.Wait(); err != nil {
				t.Errorf("exit after a shutdown: %v, want 0", err)
			}
			if took := time.Since(begin); took > 3*time.Second {
				t.Errorf("the shutdown took %s", took)
			}
			if job := y.job(0); job[1] != "waiting" || job[5] != "" {
				t.Fatalf("job = %q, want waiting without an error", job)
			}
			y.tool(`cp "$1" "$2"`)
			y.call(0, y.workArgs("--until-empty", "--lease", "1h")...)
			if job := y.job(0); job[1] != "done" {
				t.Errorf("job = %q, want done by the next worker", job)
			}
		})
	}
}

func TestIdleWorkerStopsOnASignal(t *testing.T) {
	y := newYard(t)
	y.tool(`cp "$1" "$2"`)
	y.add("a.png")
	cmd := y.start(y.workArgs("--poll", "1h")...)
	deadline := time.Now().Add(2 * time.Second)
	for y.job(0)[1] != "done" && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	time.Sleep(50 * time.Millisecond)
	select {
	case err := <-exited:
		t.Fatalf("the worker ended by itself: %v", err)
	default:
	}
	if err := cmd.Process.Signal(syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-exited:
		if err != nil {
			t.Errorf("exit: %v, want 0", err)
		}
	case <-time.After(3 * time.Second):
		_ = cmd.Process.Kill()
		t.Error("the idle worker did not stop")
	}
}

func TestJobSurvivesAWorkerThatDies(t *testing.T) {
	y := newYard(t)
	y.tool(`exec sleep 1`)
	y.add("a.png")
	cmd := y.start(y.workArgs("--lease", "700ms")...)
	y.waitClaimed(cmd)
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	if job := y.job(0); job[1] != "claimed" || job[2] != "1" {
		t.Fatalf("job = %q, want claimed by the dead worker", job)
	}
	y.tool(`cp "$1" "$2"`)
	y.call(0, y.workArgs("--until-empty")...)
	if job := y.job(0); job[1] != "done" || job[2] != "2" {
		t.Errorf("job = %q, want done by attempt 2", job)
	}
}

func TestResultAfterTheLeaseIsRefused(t *testing.T) {
	y := newYard(t)
	y.tool(`if mkdir "` + y.path("first") + `" 2>/dev/null; then sleep 1; echo late >&2; exit 1; fi; cp "$1" "$2"`)
	y.add("a.png")
	y.call(0, y.workArgs("--until-empty", "--workers", "2", "--lease", "300ms")...)
	if job := y.job(0); job[1] != "done" || job[2] != "2" || job[5] != "" {
		t.Errorf("job = %q, want the result of attempt 2", job)
	}
}

func TestWrongWorkFlags(t *testing.T) {
	y := newYard(t)
	y.tool(`cp "$1" "$2"`)
	y.add("a.png")
	for _, flags := range [][]string{{"--lease", "0s"}, {"--max-attempts", "0"}, {"--workers", "0"}, {"--poll", "0s"}} {
		y.call(2, y.workArgs(append(flags, "--until-empty")...)...)
	}
	if job := y.job(0); job[1] != "waiting" {
		t.Errorf("job = %q, want untouched", job)
	}
}

func TestLeaseEndsAtItsEndTime(t *testing.T) {
	at := time.Date(2026, 5, 4, 12, 0, 0, 0, time.UTC)
	policy := domain.Policy{Lease: time.Minute, MaxAttempts: 3, RetryBase: time.Second}
	q, err := app.NewQueue(func() time.Time { return at }, policy, domain.Snapshot{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := q.Add("a.png", "a.webp"); err != nil {
		t.Fatal(err)
	}
	if job, err := q.Claim("east"); err != nil || job.Attempt != 1 {
		t.Fatalf("first claim: %+v, %v", job, err)
	}
	at = at.Add(time.Minute - 1)
	if _, err := q.Claim("west"); err == nil {
		t.Fatal("claimed before the lease was over")
	}
	at = at.Add(1)
	if job, err := q.Claim("west"); err != nil || job.Attempt != 2 {
		t.Fatalf("claim at the end of the lease: %+v, %v", job, err)
	}
	if err := q.Complete(1, 1); !errors.Is(err, domain.ErrLost) {
		t.Fatalf("old result: %v, want ErrLost", err)
	}
}
