package doctor_test

import (
	"context"
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Ancestor-only .gitignore loading, for scoped runs (Task 12)", func() {
	It("reads only the .gitignore files above the path and lists no folder", func() {
		recorded := &recordingFS{tree: ignoreTree(
			map[string]string{".gitignore": "*.tmp\n", "a/.gitignore": "!keep.tmp\n", "other/.gitignore": "*\n"},
			"a/b/keep.tmp", "a/b/x.tmp", "other/y")}

		Expect(doctor.AncestorIgnored(recorded, doctor.IgnoreInput{}, "a/b/keep.tmp", false)).To(BeFalse())
		Expect(doctor.AncestorIgnored(recorded, doctor.IgnoreInput{}, "a/b/x.tmp", false)).To(BeTrue())
		Expect(recorded.opened()).To(Equal([]string{".gitignore", "a/.gitignore", ".gitignore", "a/.gitignore"}))
		Expect(recorded.accessed).NotTo(ContainElement("other/.gitignore"))
		Expect(recorded.listed()).To(BeEmpty())
	})

	It("ignores a path below an excluded folder whatever a deeper rule says", func() {
		tree := ignoreTree(map[string]string{".gitignore": "dist/\n", "dist/.gitignore": "!*\n"}, "dist/keep")

		Expect(doctor.AncestorIgnored(tree, doctor.IgnoreInput{}, "dist/keep", false)).To(BeTrue())
	})

	When("the FS cannot tell links apart (review round 1, M3)", func() {
		It("leaves a .gitignore that is a link unapplied, as the walk does, taking its type from the parent's listing", func() {
			tree := fstest.MapFS{"shared.ignore": gitignore("x.txt\n"), "sub/.gitignore": link("../shared.ignore"), "sub/x.txt": {}}
			fsys := linklessFS{fsys: tree}
			_, verdicts, err := doctor.RunHearingIgnore(context.Background(), doctor.Input{FS: fsys})
			Expect(err).NotTo(HaveOccurred())

			ignored, known, notices := doctor.AncestorVerdict(fsys, doctor.IgnoreInput{}, doctor.Limits{}, "sub/x.txt", false)

			Expect(verdicts).To(ContainElement(doctor.IgnoreVerdict{Path: "sub/x.txt"}))
			Expect(ignored).To(BeFalse())
			Expect(known).To(BeTrue())
			Expect(notices).To(ConsistOf(notice(doctor.NoticeIgnoreFileNotApplied, "sub/.gitignore", false, reason(doctor.ReasonSymlink))))
		})
	})

	When("a .gitignore above the path cannot be used", func() {
		It("reports a .gitignore it cannot look up unreadable, and the verdict as not known", func() {
			fsys := failingPathsFS{
				tree:    ignoreTree(map[string]string{"sub/.gitignore": "x.txt\n"}, "sub/x.txt"),
				failing: map[string]error{"lstat:sub/.gitignore": fs.ErrPermission},
			}

			ignored, known, notices := doctor.AncestorVerdict(fsys, doctor.IgnoreInput{}, doctor.Limits{}, "sub/x.txt", false)

			Expect(ignored).To(BeFalse())
			Expect(known).To(BeFalse())
			Expect(notices).To(ConsistOf(notice(doctor.NoticeUnreadableFile, "sub/.gitignore", true, reason(doctor.ReasonPermission))))
		})

		It("applies the run's max_file_bytes, not the default, to the files it reads", func() {
			tree := ignoreTree(map[string]string{".gitignore": "x.txt\n"}, "x.txt")

			ignored, known, notices := doctor.AncestorVerdict(tree, doctor.IgnoreInput{}, doctor.Limits{MaxFileBytes: 4}, "x.txt", false)

			Expect(ignored).To(BeFalse())
			Expect(known).To(BeFalse())
			Expect(notices).To(ConsistOf(limitReached(".gitignore", "max_file_bytes", 4)))
		})

		It("reports a folder above the path whose listing fails, on an FS that cannot tell links apart (review round 2, N1)", func() {
			fsys := linklessFS{fsys: failingPathsFS{
				tree:    ignoreTree(map[string]string{"sub/.gitignore": "x.txt\n"}, "sub/x.txt"),
				failing: map[string]error{"open:sub": fs.ErrPermission},
			}}

			ignored, known, notices := doctor.AncestorVerdict(fsys, doctor.IgnoreInput{}, doctor.Limits{}, "sub/x.txt", false)

			Expect(ignored).To(BeFalse())
			Expect(known).To(BeFalse())
			Expect(notices).To(ConsistOf(notice(doctor.NoticeUnreadableDirectory, "sub", true, reason(doctor.ReasonPermission))))
		})

		It("reports a folder above the path it cannot look up, on an FS that can tell links apart (review round 2, N1)", func() {
			fsys := failingPathsFS{
				tree:    ignoreTree(map[string]string{"sub/.gitignore": "x.txt\n"}, "sub/x.txt"),
				failing: map[string]error{"lstat:sub": fs.ErrPermission},
			}

			ignored, known, notices := doctor.AncestorVerdict(fsys, doctor.IgnoreInput{}, doctor.Limits{}, "sub/x.txt", false)

			Expect(ignored).To(BeFalse())
			Expect(known).To(BeFalse())
			Expect(notices).To(ConsistOf(notice(doctor.NoticeUnreadableDirectory, "sub", true, reason(doctor.ReasonPermission))))
		})
	})
})
