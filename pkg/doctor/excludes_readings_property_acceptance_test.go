package doctor_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("What doctor says of claudeMdExcludes in many small repositories (the maintainer, 2026-12-26)", func() {
	texts := []string{"Text.\n", "", "@./gone.md\n", "@../docs/a.md\n", "@docs/a.md\n", "@docs/b.md\n@app/CLAUDE.md\n", "@../CLAUDE.md\n", "@~/notes.md\n"}
	names := []string{"CLAUDE.md", "AGENTS.md", "CLAUDE.local.md", "app/CLAUDE.md", "app/AGENTS.md", "app/b/AGENTS.md", "app/b/CLAUDE.md", ".claude/rules/r.md"}
	patterns := []string{"**/app/CLAUDE.md", "**/CLAUDE.md", "**/docs/a.md", "**/b/*.md", "**/app/**", "/home/app/AGENTS.md", "!**/app/**", "**/docs/b.md", "**/b/AGENTS.md", "**/.claude/rules/**", "/*/app/docs/a.md"}
	folders := []string{"/app", "/home/app", "/b", "/home/b", "/app/b", "/home/me/web", "/b/app"}

	expectSameInEachFolder := func(tree fstest.MapFS, blocked []string, about string) {
		GinkgoHelper()
		for _, folder := range folders {
			Expect(blockingIDs(doctor.RunAt(doctor.Input{FS: tree}, folder))).To(Equal(blocked), "%s: %s", folder, about)
		}
	}

	It("calls a run complete only where no folder that the repository may lie in, nor settings that Claude Code refuses, blocks on anything else", func() {
		random := rand.New(rand.NewPCG(1427, 26))
		complete, incomplete := 0, 0
		for range 1500 {
			tree := someFiles(random, names, append([]string{"Text.\n", "", "@./gone.md\n", linkToNothing}, texts...))
			listed := []string{patterns[random.IntN(len(patterns))], patterns[random.IntN(len(patterns))]}
			unset := runOnce(doctor.Input{FS: tree})
			settings := []func(...string) *fstest.MapFile{settingsWithMore, excludingSettings}[random.IntN(2)]
			tree[sharedSettings] = settings(listed...)
			mayBeRefused := string(tree[sharedSettings].Data) != string(excludingSettings(listed...).Data)

			report := runOnce(doctor.Input{FS: tree})

			if !report.Complete {
				incomplete++
				continue
			}
			complete++
			about := fmt.Sprintf("%q %v", listed, tree)
			Expect(!mayBeRefused || slices.Equal(blockingIDs(unset), blockingIDs(report))).To(BeTrue(), about)
			expectSameInEachFolder(tree, blockingIDs(report), about)
		}
		fmt.Fprintf(GinkgoWriter, "complete %d, incomplete %d\n", complete, incomplete)
		Expect(complete).To(BeNumerically(">", 200))
		Expect(incomplete).To(BeNumerically(">", 300))
	})

	It("opens each file once however many folders and settings it works out", func() {
		random := rand.New(rand.NewPCG(1427, 27))
		for range 200 {
			tree := fstest.MapFS{"docs/a.md": file("@./b.md\n"), "docs/b.md": file("Text.\n"), ".claude/settings.json": excludingSettings(patterns...)}
			for _, name := range names {
				tree[name] = file(texts[random.IntN(len(texts))])
			}
			fsys := newImportRecordingFS(tree)

			runOnce(doctor.Input{FS: fsys})

			opened := slices.DeleteFunc(slices.Clone(*fsys.names), func(call string) bool { return len(call) < 5 || call[:5] != "open:" })
			Expect(slices.Compact(sorted(opened))).To(HaveLen(len(opened)))
		}
	})
})
