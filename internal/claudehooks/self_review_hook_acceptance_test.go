package claudehooks

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	cleanReport      = `{"scope":{"policy":null},"signals":[],"summary":{"files_analyzed":1}}`
	incompleteReport = `{"scope":{"policy":null},"signals":[],"incomplete_causes":["project coverage incomplete"]}`
)

// selfReviewEnv is a sandbox for the opt-in Stop hook: a git project, a fake
// coach on PATH, and a state directory standing in for HOME.
type selfReviewEnv struct {
	home, project, bin string
}

func newSelfReviewEnv(withCommit bool, coachReport string, coachExit int) selfReviewEnv {
	GinkgoHelper()
	tmp := GinkgoT().TempDir()
	e := selfReviewEnv{home: filepath.Join(tmp, "home"), project: filepath.Join(tmp, "project"), bin: filepath.Join(tmp, "bin")}
	for _, d := range []string{e.home, e.project, e.bin} {
		Expect(os.MkdirAll(d, 0755)).To(Succeed())
	}
	e.git("init", "-q")
	if withCommit {
		e.git("-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "base")
	}
	fake := "#!/bin/sh\ncat <<'JSON'\n" + coachReport + "\nJSON\nexit " + string(rune('0'+coachExit)) + "\n"
	Expect(os.WriteFile(filepath.Join(e.bin, "coach"), []byte(fake), 0755)).To(Succeed())
	return e
}

func (e selfReviewEnv) git(args ...string) {
	GinkgoHelper()
	cmd := exec.Command("git", args...)
	cmd.Dir = e.project
	out, err := cmd.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), string(out))
}

func (e selfReviewEnv) logPath() string {
	return filepath.Join(e.home, ".local", "state", "coach", "self-review.log")
}

func (e selfReviewEnv) run(script string, optIn string, payload string) hookRun {
	GinkgoHelper()
	path, err := filepath.Abs(filepath.Join("..", "..", ".claude", "hooks", script))
	Expect(err).NotTo(HaveOccurred())
	cmd := exec.Command("bash", path)
	cmd.Stdin = strings.NewReader(payload)
	cmd.Env = []string{"HOME=" + e.home, "CLAUDE_PROJECT_DIR=" + e.project, "PATH=" + e.bin + ":/usr/bin:/bin"}
	if optIn != "" {
		cmd.Env = append(cmd.Env, "COACH_SELF_REVIEW="+optIn)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	run := hookRun{stdout: stdout.String(), stderr: stderr.String()}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		run.exitCode = exitErr.ExitCode()
	} else {
		Expect(err).NotTo(HaveOccurred())
	}
	return run
}

func (e selfReviewEnv) logLines() []map[string]any {
	GinkgoHelper()
	raw, err := os.ReadFile(e.logPath())
	Expect(err).NotTo(HaveOccurred(), "expected a per-turn log outside the repository")
	var lines []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		var m map[string]any
		Expect(json.Unmarshal([]byte(l), &m)).To(Succeed())
		lines = append(lines, m)
	}
	return lines
}

var _ = Describe("opt-in coach self-review Stop hook", func() {
	const payload = `{"stop_hook_active":false}`

	When("COACH_SELF_REVIEW is unset", func() {
		It("changes nothing: exits 0 without running coach or writing a log", func() {
			e := newSelfReviewEnv(true, incompleteReport, 3)
			run := e.run("self-review.sh", "", payload)
			Expect(run.exitCode).To(Equal(0))
			Expect(run.stdout + run.stderr).To(BeEmpty())
			Expect(e.logPath()).NotTo(BeAnExistingFile())
		})
	})

	When("COACH_SELF_REVIEW=1 and the turn is clean", func() {
		It("exits 0 and logs one unblocked turn with its wall time", func() {
			e := newSelfReviewEnv(true, cleanReport, 0)
			run := e.run("self-review.sh", "1", payload)
			Expect(run.exitCode).To(Equal(0))
			lines := e.logLines()
			Expect(lines).To(HaveLen(1))
			Expect(lines[0]).To(HaveKeyWithValue("blocked", false))
			Expect(lines[0]).To(HaveKey("wall_ms"))
		})
	})

	When("COACH_SELF_REVIEW=1 and the review is incomplete", func() {
		It("blocks with exit 2, names the cause, and logs blocked", func() {
			e := newSelfReviewEnv(true, incompleteReport, 3)
			run := e.run("self-review.sh", "1", payload)
			Expect(run.exitCode).To(Equal(2))
			Expect(run.stderr).To(ContainSubstring("coach self-review is not clean"))
			Expect(e.logLines()[0]).To(HaveKeyWithValue("blocked", true))
		})
	})

	When("COACH_SELF_REVIEW=1 and the repository has no base commit", func() {
		It("says the base is missing and does not block", func() {
			e := newSelfReviewEnv(false, incompleteReport, 3)
			run := e.run("self-review.sh", "1", payload)
			Expect(run.exitCode).To(Equal(1))
			Expect(run.stderr).To(ContainSubstring("no base commit"))
			Expect(e.logLines()[0]).To(HaveKeyWithValue("blocked", false))
		})
	})

	When("a coach binary is built from the tree at session start", func() {
		It("does nothing unless COACH_SELF_REVIEW=1", func() {
			e := newSelfReviewEnv(true, cleanReport, 0)
			envFile := filepath.Join(GinkgoT().TempDir(), "env")
			path, _ := filepath.Abs(filepath.Join("..", "..", ".claude", "hooks", "coach-path.sh"))
			cmd := exec.Command("bash", path)
			cmd.Env = []string{"HOME=" + e.home, "CLAUDE_PROJECT_DIR=" + e.project, "CLAUDE_ENV_FILE=" + envFile, "PATH=" + e.bin + ":/usr/bin:/bin"}
			Expect(cmd.Run()).To(Succeed())
			Expect(envFile).NotTo(BeAnExistingFile())
		})
	})

	Describe("registration in .claude/settings.json", func() {
		var hooks map[string][]struct {
			Matcher string `json:"matcher"`
			Hooks   []struct {
				Args []string `json:"args"`
			} `json:"hooks"`
		}

		BeforeEach(func() {
			raw, err := os.ReadFile(filepath.Join("..", "..", ".claude", "settings.json"))
			Expect(err).NotTo(HaveOccurred())
			var s struct {
				Hooks map[string][]struct {
					Matcher string `json:"matcher"`
					Hooks   []struct {
						Args []string `json:"args"`
					} `json:"hooks"`
				} `json:"hooks"`
			}
			Expect(json.Unmarshal(raw, &s)).To(Succeed())
			hooks = s.Hooks
		})

		args := func(event string) []string {
			var all []string
			for _, reg := range hooks[event] {
				for _, h := range reg.Hooks {
					all = append(all, strings.Join(h.Args, " "))
				}
			}
			return all
		}

		It("runs self-review.sh on Stop", func() {
			Expect(strings.Join(args("Stop"), "\n")).To(ContainSubstring(".claude/hooks/self-review.sh"))
		})
		It("puts coach on PATH from SessionStart", func() {
			Expect(strings.Join(args("SessionStart"), "\n")).To(ContainSubstring(".claude/hooks/coach-path.sh"))
		})
		It("leaves the PreToolUse and SubagentStop hooks unchanged", func() {
			Expect(args("PreToolUse")).To(Equal([]string{"${CLAUDE_PROJECT_DIR}/.claude/hooks/verify-context-relay.sh"}))
			Expect(args("SubagentStop")).To(Equal([]string{
				"${CLAUDE_PROJECT_DIR}/.claude/hooks/verify-review-verdict.sh",
				"${CLAUDE_PROJECT_DIR}/.claude/hooks/verify-review-verdict.sh",
			}))
		})
	})
})
