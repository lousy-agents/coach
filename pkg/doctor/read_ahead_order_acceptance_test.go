package doctor_test

import (
	"fmt"
	"slices"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("which folders doctor.Run lists ahead with ParallelReads", func() {
	// Each spec holds one listing back until another has begun, so it fails when that one waits for the first.
	DescribeTable("goes on listing while one folder is slow", func(held, until string, in doctor.Input, folders map[string][]string) {
		tree := madeOf(folders)
		tree.held, tree.enough = held, func(listed []string) bool { return slices.Contains(listed, until) }

		in.FS, in.ParallelReads = tree, true
		runOnce(in)

		Expect(slices.Concat(tree.before, tree.meanwhile)).To(ContainElement(until))
	},
		Entry("below the folders beside it", "a", "b/1/2/3", doctor.Input{}, map[string][]string{
			".": {"a/", "b/"}, "b": {"1/"}, "b/1": {"2/"}, "b/1/2": {"3/"},
		}),
		Entry("below a folder with a .gitignore, when none applies", "a", "b/1", doctor.Input{Ignore: doctor.IgnoreInput{Disable: true}}, map[string][]string{
			".": {"a/", "b/"}, "b": {".gitignore", "1/"},
		}),
		Entry("below a folder whose .gitignore cannot be read, and so applies nothing", "a", "b/1", doctor.Input{}, map[string][]string{
			".": {"a/", "b/"}, "b": {".gitignore", "1/"},
		}),
		Entry("down to the last folder that max_depth allows", "a", "b/1/2", doctor.Input{Limits: doctor.Limits{MaxDepth: 3}}, map[string][]string{
			".": {"a/", "b/"}, "b": {"1/"}, "b/1": {"2/"},
		}),
		Entry("after the walk has taken more entries than the readers may hold", "f000180", "f000185", doctor.Input{}, foldersOfFiles(200, 100)),
		Entry("after more listings than max_ignore_steps would allow if each took its most", "g000180", "g000185/g000185-000000",
			doctor.Input{Limits: doctor.Limits{MaxIgnoreSteps: 200_000}}, groupsOfFolders(200, 1)),
	)

	It("goes on listing beside folders with very many files", func() {
		folders := foldersOfFiles(8, 9_900)
		folders["."] = append([]string{"a/"}, folders["."]...)
		folders["a"], folders["a/b"] = []string{"b/"}, []string{"c/"}
		tree := madeOf(folders)
		tree.held, tree.enough = "a", func(listed []string) bool { return len(listed) > 5 }

		runOnce(doctor.Input{FS: tree, ParallelReads: true})

		Expect(len(tree.before) + len(tree.meanwhile)).To(BeNumerically(">", 4))
	})

	It("lists below a folder with a .gitignore of its own, but nothing that it leaves out", func() {
		tree := madeOf(map[string][]string{
			".": {"a/", "b/"}, "b": {".gitignore", "hidden/", "kept/"}, "b/kept": {"below/", "hidden/"},
		})
		tree.ignores = map[string]string{"b/.gitignore": "hidden/\n"}
		tree.held, tree.enough = "a", func(listed []string) bool { return slices.Contains(listed, "b/kept/below") }

		runOnce(doctor.Input{FS: tree, ParallelReads: true})

		Expect(slices.Concat(tree.before, tree.meanwhile)).To(ContainElement("b/kept/below"))
		Expect(tree.listed).NotTo(ContainElement(HaveSuffix("hidden")))
		Expect(tree.opened).To(Equal([]string{"b/.gitignore"}))
	})

	It("lists the folders that the walk reaches first before the others", func() {
		tree := madeOf(map[string][]string{".": namesWith("f", 1_000, "/")})
		tree.held, tree.enough = "f000000", func(listed []string) bool { return len(listed) > 100 }

		runOnce(doctor.Input{FS: tree, ParallelReads: true})

		early := slices.Concat(tree.before, tree.meanwhile)[:50]
		Expect(early).To(HaveEach(Satisfy(func(folder string) bool { return folder < "f000060" })))
	})
})

// foldersOfFiles has folders in its root, with files in each.
func foldersOfFiles(folders, files int) map[string][]string {
	made := map[string][]string{".": namesWith("f", folders, "/")}
	for _, folder := range namesWith("f", folders, "") {
		made[folder] = namesWith("x", files, ".ts")
	}
	return made
}

// groupsOfFolders has groups in its root, with empty folders in each, behind a folder "a".
func groupsOfFolders(groups, folders int) map[string][]string {
	made := map[string][]string{".": append([]string{"a/"}, namesWith("g", groups, "/")...)}
	for _, group := range namesWith("g", groups, "") {
		made[group] = namesWith(fmt.Sprintf("%s-", group), folders, "/")
	}
	return made
}
