package noshow

import (
	"context"
	"io/fs"
)

// walker walks one tree. It reads only through the caller's FS and keeps its state on the value, so no walk can leak
// into another.
type walker struct {
	ctx    context.Context
	fsys   fs.FS
	links  fs.ReadLinkFS // nil when the FS cannot read symbolic links
	limits Limits
	spec   specData
	// files are in the order the walk admitted them; the report sorts them.
	files   []walkedFile
	notices []Notice
	// entries counts every directory entry examined, and every directory, link and file a copy through a link
	// reaches, against limits.MaxEntries.
	entries int
	stopped bool
	// err ends the run: ctx.Err() when the context ended, which contextEnded marks, or ErrInvalidInput when the FS
	// panicked.
	err          error
	contextEnded bool
	// dirs holds every directory the run listed, by real path, so none is listed twice.
	dirs map[string]*realDir
	// known holds what the run learned about a real path that no listing in dirs shows (knownFact), so none is asked twice.
	known map[string]pathFact
	// knownMissing counts the paths in known with nothing there.
	knownMissing missingMemory
	// noticed holds the walk's notices by path, those of notices it has seen.
	noticed      map[string][]Notice
	noticedUntil int
	// linkTexts holds each link's text the walk read, and resolved where each link the run met leads.
	linkTexts map[string]string
	resolved  map[string]linkTarget
	// dirParts holds where the folder part of a link's own text leads from the folder the link sits in (dirPart).
	dirParts map[dirPartKey]dirPart
	// dirLinks are the links to directories the walk met at their own path.
	dirLinks []dirLink
	copies   copyState
	// work counts the steps the run takes beyond its FS calls: link segments resolved, edges a search follows and
	// entries a copy goes through, so a spec can check its cost grows with the tree, whatever the machine's speed.
	work int
	// nextCheck is the work count at which step next looks at the context. A threshold, not a multiple of
	// stepsBetweenChecks, because other code adds to work in larger amounts and could step over every multiple
	// (review round 2, R2-H1a).
	nextCheck int
	// onQuiet, when a spec sets it, hears each link a copy judges quiet, at the first path the copy asks, so the
	// differential spec can check the judgement against a brute-force walk below the link's target.
	onQuiet func(path, target string)
	// ahead lists folders before the walk reaches them, and is nil where it may not.
	ahead         *readAhead
	parallelReads bool
	paths         pathNodes
	contexts      agentContexts
	ignore        ignoreState
	ignoredLoads  ignoredLoads
	excludes      claudeExcludes
	// folder is the path that excludes takes the repository to lie at.
	folder string
	// asked holds what the run found out about each path it asked excludes about.
	asked map[string]bool
	// settingsSure marks a settings file that Claude Code has nothing to refuse for.
	settingsSure bool
	// ignoreFiles holds each real .gitignore the run read, by real path, so none is read twice (consensus panel Q16).
	ignoreFiles map[string]ignoreFile
	// ignoreBytes is how many bytes of .gitignore files the run has compiled, against max_ignore_bytes.
	ignoreBytes int64
	// ignoreWork is what the run spent on matching ignore patterns, against max_ignore_steps.
	ignoreWork ignoreWork
	// ignoreNoticed holds each real .gitignore whose notice was reported.
	ignoreNoticed map[string]bool
	// opened holds the result of each real file the run opened, so a check that opens the same file reuses it.
	opened map[string]error
	// fileNoticed holds each path whose .gitignore already got an unreadable-file notice or a max_file_bytes
	// limit-reached notice, so the agent-file check gives it no second one.
	fileNoticed map[string]bool
	// texts holds what the run read from each real agent file, so none is read or parsed twice (consensus panel Q16).
	texts map[string]agentText
	// applyTo gathers facts.apply_to, and rulePaths facts.rule_paths.
	applyTo, rulePaths patternFacts
	// frontmatterReaders says, for the real file behind each Markdown agent path, whose reading of its frontmatter the run
	// needs, and keyProblems gathers what those readers do not read.
	frontmatterReaders map[string]frontmatterReaders
	keyProblems        keyProblems
	// mentions is what the rule about @ mentions in Claude Code's commands and skills builds.
	mentions mentionState
	// imports is what the import checks build; withImports marks a read they make, which keeps the file's tokens, and
	// agentReals holds the real file behind every agent path. importListings holds, for an FS that cannot read
	// symbolic links, each folder the checks listed to look at a path, with the reason its listing failed, if it did.
	imports     importState
	withImports bool
	// rereading marks a second reading of the import checks, which reports nothing.
	rereading      bool
	agentReals     map[string]bool
	importListings map[string]NoticeReason
	// walkEnded is set when the walk ended early for an ended context or a broken FS.
	walkEnded bool
	// walkNotices is how many of notices the walk itself gave, and excludedLinks the links out of the tree that
	// claudeMdExcludes names.
	walkNotices   int
	excludedLinks []string
	// dead is where the walk and the copies met a link to nothing at an agent file's path, and danglingLinks what the checks
	// make of each.
	dead          deadLinks
	danglingLinks []danglingLink
	// hooks holds the scripts that the hooks in Claude Code's settings run, and inSkill whether a folder is that of a skill or
	// lies below one, for those a check asked about.
	hooks   hookScripts
	inSkill map[string]bool
	// classified holds the admitted files sorted and classified once the walk is done (walker.classification).
	classified *fileClasses
	// references is what the broken-reference rule builds.
	references referenceState
	// scope is what a scoped run covers, nil in a full one.
	scope *runScope
	// rules holds what the custom rules gave.
	rules ruleResults
}

// walkedFile is a file the walk admitted. A harness loads it at path, and it is read at real, the same file with every
// symbolic link resolved.
type walkedFile struct {
	path string
	real string
}

// walkDir is a directory the walk lists or copies: where a harness sees it, where it is read, how deep it is below
// the root, and, in a copy through a link, the agent context of its path.
type walkDir struct {
	path  string
	real  string
	depth int
	ctx   string
	// ignore holds the ignore frames of the folders above, or, once the directory is listed, those that apply to its
	// entries.
	ignore ignoreFrames
}

func newWalker(ctx context.Context, fsys fs.FS, limits Limits, spec specData) *walker {
	links, _ := fsys.(fs.ReadLinkFS)
	return &walker{
		ctx: ctx, fsys: fsys, links: links, limits: limits, spec: spec,
		dirs: map[string]*realDir{}, known: map[string]pathFact{}, linkTexts: map[string]string{},
		resolved: map[string]linkTarget{}, dirParts: map[dirPartKey]dirPart{}, copies: newCopyState(), paths: newPathNodes(),
		contexts: newAgentContexts(spec), imports: newImportState(nil), ignoreFiles: map[string]ignoreFile{}, opened: map[string]error{},
		texts: map[string]agentText{}, fileNoticed: map[string]bool{}, agentReals: map[string]bool{}, importListings: map[string]NoticeReason{},
		dead:          newDeadLinks(),
		inSkill:       map[string]bool{},
		references:    referenceState{fates: map[string]missingFate{}, folders: map[string]missingFolder{}, submodules: newSubmodulePaths()},
		applyTo:       patternFacts{limitName: "max_apply_to_bytes", limit: limits.MaxApplyToBytes},
		rulePaths:     patternFacts{limitName: "max_rule_paths_bytes", limit: limits.MaxRulePathsBytes},
		ignoreNoticed: map[string]bool{}, nextCheck: stepsBetweenChecks, folder: unknownFolder,
	}
}

// walkTree walks the tree in name order, depth first, listing each real directory once, then copies the files below
// each link to a directory to the link's path, looks for the ignored files that an agent loads all the same, and
// reports each link cycle once.
func (w *walker) walkTree() {
	w.walkFromRoot()
	w.followDirectoryLinks()
	w.lookAtIgnored()
	w.reportCycles()
}

func (w *walker) walkFromRoot() {
	w.ahead = w.startReadAhead()
	defer func() {
		w.ahead.stop()
		w.ahead = nil
	}()
	w.walkDirectory(walkDir{path: ".", real: "."})
}

func (w *walker) admit(path, real string) {
	w.files = append(w.files, walkedFile{path: path, real: real})
}

func (w *walker) notice(code NoticeCode, path string, detail NoticeDetail) {
	w.notices = append(w.notices, newNotice(code, path, detail))
}

func joinRepoPath(dir, name string) string {
	if dir == "." {
		return name
	}
	return dir + "/" + name
}
