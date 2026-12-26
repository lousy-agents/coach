package doctor_test

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// observedMentions is which files one version of Claude Code put before the model for the @ mentions in one of its own
// files, Reads, when that was used. It is recorded data: no test runs Claude Code.
type observedMentions struct {
	ClaudeCode string `json:"claude_code"`
	Rows       []struct {
		About  string            `json:"about"`
		Reads  string            `json:"reads"`
		Files  map[string]string `json:"files"`
		Loaded []string          `json:"loaded"`
		// Arguments is what the person typed after the command, and StartedIn the folder the session started in, when that
		// was not the root.
		Arguments string `json:"arguments"`
		StartedIn string `json:"started_in"`
	} `json:"rows"`
}

func readObservedMentions() observedMentions {
	body, err := os.ReadFile("testdata/claude-code/mentions-2.1.358.json")
	if err != nil {
		panic(err)
	}
	var observed observedMentions
	if err := json.Unmarshal(body, &observed); err != nil {
		panic(err)
	}
	return observed
}

var _ = Describe("which files Claude Code 2.1.358 loaded for the @ mentions in a command, a skill and other files (docs/doctor/claude-code-load-set.md)", func() {
	mentionsBrokenWithout := func(files map[string]string, left string) []string {
		tree := fstest.MapFS{}
		for name, content := range files {
			if name != left {
				tree[name] = file(content)
			}
		}
		return subjectsOf(runOnce(doctor.Input{FS: tree}), brokenMention)
	}
	// broken are the rows with a mention that Claude Code found no file for, by its subject.
	broken := map[string][]string{
		"command missing: both places": {"docs/gone.md"}, "skill missing: both places": {"docs/gone.md"},
		"command: only beside it": {"docs/x.md", "x.md"}, "skill: only beside it": {"docs/x.md", "x.md"},
		"backslash between folders": {`docs\x.md`}, "escaped space": {"docs/s p.md"},
	}
	// differs are the rows whose mentions doctor does not decide, or decides for another session, each with the reason.
	differs := map[string]string{
		"from a session started in a folder": "doctor takes the session to start in the root, where it finds r.md",
		"above the root":                     "doctor does not look outside the repository",
		"$ARGUMENTS in the path":             "Claude Code fills in what the person types",
		"$0 in the path":                     "Claude Code fills in what the person types",
		"a named argument in the path":       "Claude Code fills in what the person types",
		"${CLAUDE_SKILL_DIR}":                "doctor does not fill in the skill's folder",
		"${CLAUDE_PROJECT_DIR}":              "doctor does not fill in the project's folder",
		"path in double quotes":              "doctor does not read a path in double quotes",
	}
	// inCode are the rows whose mention stands in code or a comment, where doctor takes a missing file for an example.
	inCode := []string{"command code: both places", "skill code: both places", "fence", "indented code", "html comment"}

	for _, row := range readObservedMentions().Rows {
		It(row.About, func() {
			Expect(mentionsBrokenWithout(row.Files, "")).To(ConsistOf(broken[row.About]), "with every file there")
		})

		if broken[row.About] != nil || differs[row.About] != "" {
			continue
		}
		It(row.About+", with one file missing", func() {
			others := slices.DeleteFunc(slices.Sorted(maps.Keys(row.Files)), func(name string) bool { return name == row.Reads })
			for _, name := range others {
				isMissed := slices.Contains(row.Loaded, name) && name != "notes" && !slices.Contains(inCode, row.About)
				Expect(len(mentionsBrokenWithout(row.Files, name)) > 0).To(Equal(isMissed), "without "+name)
			}
		})
	}
})
