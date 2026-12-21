package doctor_test

import (
	"context"
	"io/fs"
	"path"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/gomega"
)

// expectNoQuietLinkHidesAnything runs tree and checks, for each link a copy judged quiet, that a brute-force walk below
// its target with the copy's ignore rules meets nothing that decides.
func expectNoQuietLinkHidesAnything(tree fstest.MapFS) {
	_, quiet, err := doctor.RunHearingQuiet(context.Background(), doctor.Input{FS: tree})
	Expect(err).NotTo(HaveOccurred())
	r := newReferenceRun(newReferenceTree(tree), doctor.Limits{}, false)
	r.walk(".", 0)
	for _, q := range quiet {
		brute := bruteIgnored{r: r, fsys: tree, onPath: map[string]int{}}
		Expect(brute.loudAt(q.Path, q.Target)).To(BeFalse(), "link %q to %q", q.Path, q.Target)
	}
}

// bruteIgnored walks every path below a link as a copy would see it, deciding each entry's ignore rules by
// ancestor-only loading at its alias path, entering each real folder at most twice on one path.
type bruteIgnored struct {
	r      *referenceRun
	fsys   fs.FS
	onPath map[string]int
}

// loudAt reports an entry below the real folder target, reached at at, that a copy would admit as an agent file or
// report as undecided, or an ignored entry at an agent location that its own folder's .gitignore ignores, which the
// copy would report as an ignored agent file (point 5, condition 4).
func (b bruteIgnored) loudAt(at, target string) bool {
	if b.onPath[target] >= 2 {
		return false
	}
	b.onPath[target]++
	defer func() { b.onPath[target]-- }()
	for _, name := range b.r.tree.keyed(target) {
		if b.entryLoud(at, target, name) {
			return true
		}
	}
	return false
}

func (b bruteIgnored) entryLoud(at, target, name string) bool {
	p, rp := at+"/"+name, joinPath(target, name)
	if doctor.AncestorIgnored(b.fsys, doctor.IgnoreInput{}, p, b.r.tree.dirs[rp]) {
		return doctor.MayHoldAgentFiles(p, b.r.tree.files[rp]) && ownFileIgnores(b.fsys, target, name, b.r.tree.dirs[rp])
	}
	return b.r.decides(target, at, name) || b.below(p, rp)
}

// ownFileIgnores reports whether the .gitignore of the real folder dir, when it is a regular file, ignores its entry
// name.
func ownFileIgnores(fsys fs.FS, dir, name string, isDir bool) bool {
	info, err := fs.Lstat(fsys, joinPath(dir, ".gitignore"))
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	content, err := fs.ReadFile(fsys, joinPath(dir, ".gitignore"))
	Expect(err).NotTo(HaveOccurred())
	return doctor.IgnoredByOwnFile(content, name, isDir)
}

func (b bruteIgnored) below(p, rp string) bool {
	switch {
	case b.r.tree.files[rp] || doctor.SkipsName(path.Base(path.Dir(p)), path.Base(p)):
		return false
	case b.r.tree.dirs[rp]:
		return b.loudAt(p, rp)
	}
	t := b.r.tree.target(rp)
	return t.isDir && t.real != "." && b.loudAt(p, t.real)
}
