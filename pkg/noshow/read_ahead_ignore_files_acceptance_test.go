package noshow_test

import (
	"context"
	"fmt"
	"io/fs"
	"runtime"
	"strings"
	"testing/fstest"
	"time"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the .gitignore files that noshow.Run reads ahead with ParallelReads", func() {
	DescribeTable("give the report of a run that lists one folder at a time, whatever a limit cuts",
		func(most int, limitsOf func(value int) noshow.Limits) {
			for value := 1; value <= most; value++ {
				one, several := newModules(), newModules()
				several.everyTaking = 20 * time.Microsecond

				want := runListing(noshow.Input{FS: one, Limits: limitsOf(value)})
				got := runListing(noshow.Input{FS: several, ParallelReads: true, Limits: limitsOf(value)})

				Expect(got).To(Equal(want), "limit %d", value)
				Expect(sortedNames(several.opened())).To(HaveExactElements(distinct(several.opened())...), "limit %d", value)
			}
		},
		Entry("max_ignore_bytes", 260, func(value int) noshow.Limits { return noshow.Limits{MaxIgnoreBytes: int64(value)} }),
		Entry("max_file_bytes", 60, func(value int) noshow.Limits { return noshow.Limits{MaxFileBytes: int64(value)} }),
		Entry("max_ignore_steps", 200, func(value int) noshow.Limits { return noshow.Limits{MaxIgnoreSteps: value} }),
		Entry("max_entries", 120, func(value int) noshow.Limits { return noshow.Limits{MaxEntries: value} }),
		Entry("max_depth", 5, func(value int) noshow.Limits { return noshow.Limits{MaxDepth: value} }),
	)

	It("are few more bytes than max_ignore_bytes allows", func() {
		folders := foldersOfFiles(200, 0)
		ignores := map[string]string{}
		for _, folder := range namesWith("f", 200, "") {
			folders[folder] = []string{".gitignore"}
			ignores[folder+"/.gitignore"] = strings.Repeat("other-name/\n", 100)
		}
		tree := madeOf(folders)
		tree.ignores, tree.held = ignores, firstFolder(folders)

		runOnce(noshow.Input{FS: tree, ParallelReads: true, Limits: noshow.Limits{MaxIgnoreBytes: 12_000}})

		Expect(len(tree.opened)).To(BeNumerically("<=", 16))
	})

	It("are the ones that a run that lists one folder at a time opens", func() {
		one, several := newModules(), newModules()

		runOnce(noshow.Input{FS: one})
		runOnce(noshow.Input{FS: several, ParallelReads: true})

		Expect(sortedNames(several.opened())).To(Equal(sortedNames(one.opened())))
	})

	It("are none when the caller turns ignoring off", func() {
		tree := newModules()

		runOnce(noshow.Input{FS: tree, ParallelReads: true, Ignore: noshow.IgnoreInput{Disable: true}})

		Expect(tree.opened()).NotTo(ContainElement(HaveSuffix(".gitignore")))
	})

	DescribeTable("leave it to the walk what is below", func(lines int, limits noshow.Limits) {
		tree := madeOf(map[string][]string{".": {".gitignore", "a/", "b/"}, "b": {".gitignore", "hidden/"}})
		tree.ignore = "hidden/\n"
		tree.ignores = map[string]string{"b/.gitignore": "!hidden/\n" + strings.Repeat("# a comment\n", lines)}
		tree.held = "a"

		runOnce(noshow.Input{FS: tree, ParallelReads: true, Limits: limits})

		Expect(tree.meanwhile).NotTo(ContainElement("b/hidden"))
	},
		Entry("where one is larger than max_file_bytes, and so applies nothing", 100, noshow.Limits{MaxFileBytes: 1_000}),
		Entry("where one takes long to compile", 10_000, noshow.Limits{}),
	)

	DescribeTable("refuse an FS that breaks while a reader opens one", func(breaks func()) {
		tree := madeOf(map[string][]string{".": {"a/", "b/"}, "b": {".gitignore"}})
		tree.ignores = map[string]string{"b/.gitignore": "hidden/\n"}
		begun := make(chan struct{})
		tree.inside = func(name string) {
			switch name {
			case "a":
				<-begun
			case "b/.gitignore":
				close(begun)
				breaks()
			}
		}
		ended := make(chan error, 1)

		go func() {
			_, err := noshow.Run(context.Background(), noshow.Input{FS: tree, ParallelReads: true})
			ended <- err
		}()

		Eventually(ended, 5*time.Second).Should(Receive(MatchError(noshow.ErrInvalidInput)))
	},
		Entry("with a panic", func() { panic("index out of range [3] with length 3") }),
		Entry("by ending the goroutine", runtime.Goexit),
	)
})

// modules is a tree with a .gitignore in every module: ones that apply, and ones that are a link, a folder, large or
// unreadable.
type modules struct{ *sharedFS }

func newModules() modules {
	tree := fstest.MapFS{".gitignore": {Data: []byte("*.log\n")}, "AGENTS.md": {Data: []byte("@m1/build/x.md\n")}}
	for module := range 12 {
		name := fmt.Sprintf("m%d", module)
		for _, file := range []string{"/AGENTS.md", "/build/x.md", "/src/deep/AGENTS.md", "/src/x.log"} {
			tree[name+file] = &fstest.MapFile{}
		}
		ignore := &fstest.MapFile{Data: []byte("build/\n!src/x.log\n")}
		switch module % 6 {
		case 1:
			ignore = &fstest.MapFile{Data: []byte("../AGENTS.md"), Mode: fs.ModeSymlink}
		case 2:
			ignore = &fstest.MapFile{Mode: fs.ModeDir}
			tree[name+"/.gitignore/AGENTS.md"] = &fstest.MapFile{}
		case 3:
			ignore.Data = []byte(strings.Repeat("build/\n", 6))
		}
		tree[name+"/.gitignore"] = ignore
	}
	return modules{newSharedFS(tree)}
}

func (m modules) Open(name string) (fs.File, error) {
	file, err := m.sharedFS.Open(name)
	if name == "m4/.gitignore" || name == "m10/.gitignore" {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrPermission}
	}
	return file, err
}

func distinct(names []string) []any {
	var kept []any
	for _, name := range sortedNames(names) {
		if len(kept) == 0 || kept[len(kept)-1] != name {
			kept = append(kept, name)
		}
	}
	return kept
}
