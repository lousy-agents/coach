package latency_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	brokenInstructions = "# Shop\n\n@docs/gone.md\n"
	soundInstructions  = "# Shop\n\n@docs/style.md\n"
)

// toolCall is what Claude Code writes to a hook's standard input for its Write tool.
func toolCall(event, project, name, content string) []byte {
	GinkgoHelper()
	call, err := json.Marshal(map[string]any{
		"session_id": "0c5f3a", "transcript_path": "/tmp/session.jsonl", "cwd": project, "permission_mode": "default",
		"hook_event_name": event, "tool_name": "Write",
		"tool_input": map[string]string{"file_path": filepath.Join(project, filepath.FromSlash(name)), "content": content},
	})
	Expect(err).NotTo(HaveOccurred())
	return call
}

type hookAnswer struct {
	code           int
	stdout, stderr string
}

// stopsTheEdit looks for the finding too, since a Go program that panics also exits with 2.
func (a hookAnswer) stopsTheEdit() bool { return a.code == 2 && strings.Contains(a.stderr, goneFile) }

func (a hookAnswer) letsItGoOn() bool { return a.code == 0 && a.stderr == "" }

func askHook(binary, project string, call []byte) hookAnswer {
	GinkgoHelper()
	var stdout, stderr bytes.Buffer
	hook := exec.Command(binary)
	hook.Env = append(os.Environ(), "CLAUDE_PROJECT_DIR="+project)
	hook.Stdin, hook.Stdout, hook.Stderr = bytes.NewReader(call), &stdout, &stderr
	if err := hook.Run(); err != nil {
		Expect(err).To(BeAssignableToTypeOf(&exec.ExitError{}), "the hook did not start")
	}
	return hookAnswer{hook.ProcessState.ExitCode(), stdout.String(), stderr.String()}
}

var _ = Describe("a hook that a reader builds from the package's Examples", func() {
	var project string

	BeforeEach(func() {
		project = GinkgoT().TempDir()
		shop := newRepository()
		shop.add("docs/style.md", "# Style\n")
		shop.add("CLAUDE.md", soundInstructions)
		Expect(shop.writeTo(project)).To(Succeed())
	})

	When("Claude Code asks before a Write, as ExampleOverlay's hook", func() {
		It("stops an edit that adds a broken @import, with the finding on stderr, and lets a clean one go on in silence", func() {
			hook := buildHook("example_overlay_test.go")

			broken := askHook(hook, project, toolCall("PreToolUse", project, "CLAUDE.md", brokenInstructions))
			clean := askHook(hook, project, toolCall("PreToolUse", project, "CLAUDE.md", soundInstructions))

			Expect(broken.code).To(Equal(2))
			Expect(broken.stderr).To(ContainSubstring(`"CLAUDE.md" line 3: noshow/malformed-claude-import about "docs/gone.md"`))
			Expect(clean).To(Equal(hookAnswer{}))
		})
	})

	When("Claude Code tells it of a Write, as ExampleRun_hook's hook", func() {
		It("names the broken @import that the Write left, and says nothing after a clean one", func() {
			hook := buildHook("example_hook_test.go")
			write := func(content string) hookAnswer {
				Expect(os.WriteFile(filepath.Join(project, "CLAUDE.md"), []byte(content), 0o644)).To(Succeed())
				return askHook(hook, project, toolCall("PostToolUse", project, "CLAUDE.md", content))
			}

			broken, clean := write(brokenInstructions), write(soundInstructions)

			Expect(broken.code).To(Equal(2))
			Expect(broken.stderr).To(ContainSubstring(`"CLAUDE.md":3 noshow/malformed-claude-import "docs/gone.md"`))
			Expect(clean).To(Equal(hookAnswer{}))
		})
	})
})
