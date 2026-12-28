package noshow_test

import (
	"fmt"
	"math/rand/v2"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var (
	loadedByClaude  = regexp.MustCompile(`^(.*/)?\.claude/(rules/(.*/)?[^/]*\.md|skills/[^/]*/SKILL\.md)$|^\.claude/(commands|agents)/(.*/)?[^/]*\.md$|^\.github/agents/([^/.][^/]*/)*[^/.][^/]*\.md$`)
	skillOfOthers   = regexp.MustCompile(`^\.(github|agents|claude)/skills/(.*/)?SKILL\.md$`)
	folderOfSkill   = regexp.MustCompile(`^\.(github|agents|claude)/skills/(.*/)?[^/.]+$`)
	folderOfClaude  = regexp.MustCompile(`^(.*/)?\.claude/skills/[^/.]+$`)
	belowAgentFiles = regexp.MustCompile(`^(\.(github|agents)|(.*/)?\.claude)/`)
)

// roundTree is a small repository with links back up to folders they lie in, as an agent sees it that enters each link once
// on its way down.
type roundTree struct {
	fstest.MapFS
	// blocking holds the links to nothing by which an agent loses a file or a skill, and outside those out of the repository
	// that an agent loads. mayLoad is set when one lies where noshow takes any for loaded.
	blocking, outside map[string]bool
	mayLoad           bool
}

func randomRoundTree(random *rand.Rand) *roundTree {
	pick := func(of ...string) string { return of[random.IntN(len(of))] }
	tree := &roundTree{MapFS: fstest.MapFS{"README.md": file("")}, blocking: map[string]bool{}, outside: map[string]bool{}}
	for range 1 + random.IntN(4) {
		at := pick("", "", "pdf/", "docs/", "docs/a/", "pkg/", "pkg/pdf/", ".cache/x/") + pick("SKILL.md", "SKILL.md", "a.md", "notes", "x.txt")
		tree.put(at, []*fstest.MapFile{file("Text.\n"), link("gone"), link(strings.Repeat("../", strings.Count(at, "/")) + "../out/x")}[random.IntN(3)])
	}
	if random.IntN(3) == 0 {
		tree.putAgentFolder(random, pick)
	}
	for range 1 + random.IntN(3) {
		folder := pick("", "", "", "pkg/") + pick(".claude/skills", ".claude/skills/pdf", ".claude/commands", ".claude/agents", ".claude/rules", ".github/skills", ".agents/skills", ".agents/skills/office", ".agents/skills/.old", "tools")
		up := folder + "/" + pick("up", "a", ".b")
		if random.IntN(6) == 0 {
			up = folder
		}
		tree.put(up, link(strings.TrimSuffix(strings.Repeat("../", 1+random.IntN(strings.Count(up, "/")+1)), "/")))
	}
	if tree.MapFS["tools"] == nil && random.IntN(3) == 0 {
		tree.put("tools/keep.txt", file(""))
		tree.put(pick(".agents/skills", ".claude/skills", ".claude/commands", ".github/skills"), link("../tools"))
	}
	for range random.IntN(3) {
		at, to := pick("pkg/more", "docs/more", "docs/a/more"), pick("docs", "pkg", "docs/a", "tools")
		if !strings.HasPrefix(at, to+"/") && tree.hasFolder(to) {
			tree.put(at, link(strings.Repeat("../", strings.Count(at, "/"))+to))
		}
	}
	tree.enter("", "", nil, "")
	return tree
}

// putAgentFolder makes a folder one that is an agent's own, with links in it to other folders.
func (r *roundTree) putAgentFolder(random *rand.Rand, pick func(...string) string) {
	at := pick("", "", "pkg/")
	r.put(at+pick(".claude", ".claude", ".github", ".agents"), link("."))
	if random.IntN(2) == 0 {
		r.put(at+"skills/"+pick("pdf", "office/pdf", ".old/pdf"), link("gone"))
	}
	for range 2 {
		name, to := at+pick("rules", "commands", "agents", "skills", "rules/team", "commands/team", "skills/team"), pick("docs", "docs/a", "pkg", "pkg/pdf")
		if r.hasFolder(to) {
			r.put(name, link(strings.Repeat("../", strings.Count(name, "/"))+to))
		}
	}
}

// String lists what is in the repository, for a failure.
func (r *roundTree) String() string {
	lines := []string{}
	for name, entry := range r.MapFS {
		lines = append(lines, fmt.Sprintf("%s: %s", name, entry.Data))
	}
	return strings.Join(slices.Sorted(slices.Values(lines)), "; ")
}

// hasFolder reports whether something lies below folder, and no link is there or above.
func (r *roundTree) hasFolder(folder string) bool {
	for name := range r.MapFS {
		if strings.HasPrefix(name, folder+"/") {
			return true
		}
	}
	return false
}

// put adds what at holds, unless something is there, above it or below it.
func (r *roundTree) put(at string, what *fstest.MapFile) {
	if strings.HasPrefix(path.Join(path.Dir(at), string(what.Data)), "..") && !strings.HasSuffix(string(what.Data), "out/x") {
		return
	}
	for name := range r.MapFS {
		if name == at || strings.HasPrefix(name, at+"/") || strings.HasPrefix(at, name+"/") {
			return
		}
	}
	r.MapFS[at] = what
}

// enter looks below the real folder real, which stands at the path at; both end in "/" but for the root. entered holds the
// links on the way there, and round is the path at the last of them that leads to a folder it lies in.
func (r *roundTree) enter(at, real string, entered []string, round string) {
	for name, entry := range r.MapFS {
		rest, isBelow := strings.CutPrefix(name, real)
		if !isBelow || entry.Mode.Type() == 0 || slices.Contains(entered, name) {
			continue
		}
		target := string(entry.Data)
		switch {
		case target == "gone":
			r.noteDead(at+rest, name, round)
		case strings.HasSuffix(target, "out/x"):
			r.noteOutside(at+rest, name)
		default:
			folder := strings.TrimPrefix(path.Join(path.Dir(name), target)+"/", "./")
			after := round
			if isAround(name, folder) {
				after = at + rest + "/"
			}
			r.enter(at+rest+"/", folder, append(slices.Clone(entered), name), after)
		}
	}
}

// isAround reports whether the link name leads to a folder it lies in, which ends in "/".
func isAround(name, folder string) bool { return strings.HasPrefix(name, folder) }

// noteDead takes any name in a folder of skills for a skill, but not in one that a link back up, at round, leads to.
func (r *roundTree) noteDead(at, name, round string) {
	isSkill := folderOfClaude.MatchString(at) && len(round) < len(path.Dir(at))+1 ||
		folderOfSkill.MatchString(at) && len(round) < strings.Index(at, "/skills/")+len("/skills/") && !r.isBelowSkill(at) && !strings.Contains(at[1:], "/.")
	if r.loads(at) || isSkill {
		r.blocking[name] = true
	}
}

func (r *roundTree) noteOutside(at, name string) {
	r.mayLoad = r.mayLoad || belowAgentFiles.MatchString(at)
	mayBeFolder := !strings.HasSuffix(at, ".md") && !strings.HasSuffix(at, ".txt")
	if r.loads(at) || mayBeFolder && (r.loads(at+"/SKILL.md") || r.loads(at+"/pdf/SKILL.md")) {
		r.outside[name] = true
	}
}

func (r *roundTree) loads(at string) bool {
	return loadedByClaude.MatchString(at) || skillOfOthers.MatchString(at) && !r.isBelowSkill(path.Dir(at)) && !strings.Contains(at[1:], "/.")
}

// isBelowSkill reports whether Copilot and Pi find a skill in a folder above at.
func (r *roundTree) isBelowSkill(at string) bool {
	for at = path.Dir(at); strings.Contains(at, "/"); at = path.Dir(at) {
		if found := r.lookUp(at + "/SKILL.md"); found != nil {
			return true
		}
	}
	return false
}

// lookUp returns the regular file at the path at, through links, or nil.
func (r *roundTree) lookUp(at string) *fstest.MapFile {
	real := ""
	for _, name := range strings.Split(at, "/") {
		real = path.Join(real, name)
		for hops := 0; r.MapFS[real] != nil && r.MapFS[real].Mode.Type() != 0; hops++ {
			real = path.Join(path.Dir(real), string(r.MapFS[real].Data))
			if hops > 9 || strings.HasPrefix(real, "..") {
				return nil
			}
		}
	}
	return r.MapFS[real]
}

var _ = Describe("Links in many small repositories with links back up to folders they lie in (#1486, #1496)", func() {
	It("blocks on each to nothing by which an agent loses a file, and says that the run is incomplete where an agent loads one out of the repository", func() {
		random := rand.New(rand.NewPCG(1486, 27))
		blocked, outside := 0, 0
		for range 3000 {
			tree := randomRoundTree(random)

			report := runOnce(noshow.Input{FS: tree.MapFS})

			about := tree.String()
			Expect(realsThatBlock(report, tree)).To(Equal(tree.blocking), about)
			told := map[string]bool{}
			for _, notice := range report.Notices {
				at := string(notice.Code) + " " + notice.Path
				Expect(told).NotTo(HaveKey(at), about)
				told[at] = true
			}
			if len(tree.outside) > 0 {
				Expect(report.Complete).To(BeFalse(), about)
			}
			if !report.Complete {
				Expect(len(tree.outside) > 0 || tree.mayLoad).To(BeTrue(), about)
			}
			blocked, outside = blocked+len(tree.blocking), outside+len(tree.outside)
		}
		Expect(blocked).To(BeNumerically(">", 200))
		Expect(outside).To(BeNumerically(">", 200))
	})
})

// realsThatBlock returns the links whose finding blocks, by the paths at which they are read.
func realsThatBlock(report noshow.Report, tree *roundTree) map[string]bool {
	blocking := map[string]bool{}
	for _, found := range linkFindings(report) {
		if found.Blocking {
			folder, name := path.Split(found.Path)
			real := ""
			for _, part := range strings.Split(strings.TrimSuffix(folder, "/"), "/") {
				real = path.Join(real, part)
				for tree.MapFS[real] != nil && tree.MapFS[real].Mode.Type() != 0 {
					real = path.Join(path.Dir(real), string(tree.MapFS[real].Data))
				}
			}
			blocking[path.Join(real, name)] = true
		}
	}
	return blocking
}
