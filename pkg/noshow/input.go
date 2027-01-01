package noshow

import "io/fs"

// Input is everything a run reads. Equal inputs produce equal reports.
type Input struct {
	// FS is the repository root. It is required. Run refuses an FS that panics during the walk (as a nil pointer
	// stored in the interface usually does) or answers fs.ErrInvalid for "."; any other error listing a directory is
	// reported as an unreadable-directory notice. When FS implements fs.ReadLinkFS, the walk follows symbolic links
	// that stay inside the tree; otherwise each link it meets marks the run incomplete, except one whose name the spec
	// skips, which it never resolves. It reads link text literally: "/" is the only separator. osfs turns Windows link
	// text into this form; os.DirFS and os.Root.FS on Windows do not, so there a link whose text holds "\" or a drive
	// letter reports invalid, while text that uses only "/" resolves.
	FS fs.FS
	// ParallelReads says that FS may be called from several goroutines at once. A full run then lists up to four folders
	// at a time, which about halves its time in a very large repository. It changes nothing in the report of a run that is
	// not cancelled, over a tree that stays as it is and an FS that can open the few more folders at once.
	//
	// Set it whenever FS is safe for that: it saves time from a few thousand files and folders on, and costs next to nothing
	// below. The project's own target for a full scan of 50,000 of them, 300 ms in 95 of 100 runs on GitHub's runners, is met
	// only with this field. It is a target, not a promise for your machine.
	//
	// It is safe with what osfs.Open and os.DirFS return, with an fstest.MapFS that nobody writes to during the run, and
	// with an Overlay of any of these. An FS of your own that wraps one is only as safe as its own state: a cache or a
	// counter in it needs a lock. An FS that is not safe can give a wrong report or crash the process, and Run cannot
	// recover from that. Without the field, Run calls FS from one goroutine at a time. Either way, every call has returned
	// when Run does. Only a custom rule can break these two promises, by reading from several goroutines or going on after
	// its Check returns.
	//
	// It costs a little. Up to four folders or files are open at once instead of one, and where the process may open only
	// very few, some can fail to open, which the report then says. Run also waits for the calls under way before it
	// returns, even past a deadline or a limit, and they can be for folders that it would not have reached. It gains nothing
	// where more than about 4,000 ignore patterns apply, or fewer with several stars in each, and little where most folders
	// lie side by side in one, more than 8,000 of them.
	//
	// When files change during a run, the report can mix the tree before with the tree after, with the field or without
	// it. One that moves to another folder meanwhile can be missing from a report that says it is complete. The two kinds
	// of run can miss different moves. Run again once the files are at rest.
	//
	// It has no effect in a scoped run, nor with a Matcher, which only one goroutine asks.
	ParallelReads bool
	// Ignore controls git-ignore filtering. The zero value applies every .gitignore in the tree, as
	// git check-ignore --no-index does, and nothing from outside it.
	Ignore IgnoreInput
	// Limits bounds the walk. A zero field takes its default; a negative field is invalid.
	Limits Limits
	// Rules are the caller's own checks, run after the built-in ones in this order; their findings join the built-in
	// findings in the report's order. Their ids are namespaced outside "noshow/" (see Rule).
	Rules []Rule
	// Paths restricts the run to those files, such as the one that an agent just edited, and nil runs over the whole tree.
	// Each is a path from the root with "/" between its names, in the form fs.ValidPath asks for, so make a hook's absolute
	// path relative first. The run finds what a full run does at those paths, but for the rules that Scope.RulesSkipped
	// and scope-undecided notices name; docs/noshow/spec.md, "Scoped runs", says what it reads. It never finds what an edit
	// breaks in another file, so run over the whole tree after a delete or a rename. A finding can stand at another path than
	// these, where a link such as .claude/skills/<name> leads to one of them, so do not filter by path. Run refuses an empty
	// slice that is not nil, since a report on no file would read as a clean one.
	Paths []string
	// ListFiles asks for every admitted file in the report's facts.files. Without it, the report carries only the
	// agent files and how many files the walk admitted, because a list of every file in a large repository costs an
	// agent reading the report many tokens.
	ListFiles bool
}

// IgnoreInput controls which ignore rules apply. Nothing outside the tree counts unless the caller passes its bytes:
// nil content is not given, and any other slice, an empty one included, is. Disable with anything else, or a Matcher
// with exclude content, which only the built-in matcher reads, is refused with ErrInvalidInput. Whatever applies, the run
// reads the files that Claude Code and Codex load by their names without asking git, such as CLAUDE.local.md, and says so
// with an ignored-agent-file notice. Any other ignored agent file, such as .claude/settings.local.json, gets that notice
// and is not checked; to have it checked, pass Disable, or a Matcher that admits it.
type IgnoreInput struct {
	// Disable turns git-ignore filtering off: no .gitignore is read and every file is admitted.
	Disable bool
	// Matcher replaces the built-in git-ignore matcher, which then reads no .gitignore.
	Matcher IgnoreMatcher
	// InfoExclude is the content of .git/info/exclude, when the caller wants it applied. It ranks below every
	// .gitignore in the tree and above GlobalExcludes, as in git.
	InfoExclude []byte
	// GlobalExcludes is the content of the file core.excludesFile names, when the caller wants it applied. It ranks
	// below everything else.
	GlobalExcludes []byte
}

// IgnoreMatcher decides whether a repo-relative, "/"-separated path is ignored. The walk asks it about every entry it
// examines, by the path a harness sees, which for a file reached through a link to a folder is a path through the link.
// It passes isDir true for a folder and false for anything else, a symbolic link to a folder included, as git does.
//
// noshow/broken-reference also asks it about paths that need not exist, and nothing in the call says whether one does:
// the path a missing link target or frontmatter reference names, without its fragment, query and line number, once with
// isDir false and once with true, and each folder above it, with isDir true. When that path runs through a link to a
// folder, it asks the same about the real path. A yes to any of these questions excuses the reference, so a yes for a
// folder excuses everything below it. Only the built-in rules excuse a folder because a pattern such as logs/* matches
// all it holds: a matcher that wants a link to a missing folder excused says yes to the folder itself.
//
// So answer from the path's text and the matcher's patterns, not from the disk, and do not fail on a path that is not
// there. A path n folders deep takes up to n+2 questions, for each folder its reference is looked for from, which
// max_references counts, so keep Ignored cheap.
//
// A path is never ".", empty, absolute or above the root, never ends in "/", and is always valid UTF-8 with no NUL
// byte. Ignored must be pure: equal inputs give equal answers. A Matcher that panics ends the run with
// ErrInvalidInput.
type IgnoreMatcher interface {
	Ignored(path string, isDir bool) bool
}

// Limits bounds a run. A zero field takes its default from the spec data (pkg/noshow/spec/limits.json), shown after
// each field as it stands today; the report's inputs.limits states the limits applied.
type Limits struct {
	// MaxDepth is how many directories below the root the walk enters (10); the root is depth 0.
	MaxDepth int `json:"max_depth"`
	// MaxEntries is how many directory entries, of any kind, the walk examines (200,000), copies through links
	// included.
	MaxEntries int `json:"max_entries"`
	// MaxLinkCopies is how many folders, followed links and files the copies through links to folders reach (5,000).
	// A link to a folder of F files reached at L paths counts L×F. It also bounds, apart, how many paths past the first of
	// each the run lists for the links that lead to nothing. Hooks and other callers on a tight budget may lower
	// this and MaxEntries.
	MaxLinkCopies int `json:"max_link_copies"`
	// MaxFileBytes is the largest file, in bytes, the run reads (1,048,576): each .gitignore, each agent file, each
	// file a Claude import names and .gitmodules. One over the limit is not used and gets a limit-reached notice that
	// marks the run incomplete. The paths that the .gitmodules of submodules name may take up to as much together. Reading
	// and compiling one file includes passes over the whole of it between which the run does not look at its context,
	// about 5 ms for each MiB, so raising this lets a run return that much later past its deadline.
	MaxFileBytes int64 `json:"max_file_bytes"`
	// MaxEdges is how many imports the run records in facts.edges (1,000). A run takes longer the more it records, about a
	// second for 100,000 missing ones. It does not bound how many paths in a list item's code spans the run looks up,
	// since one that names no file is not recorded: 1 MiB of them takes about half a second, and so does 1 MiB in an HTML
	// block. The edges that are no import, those of status glued and in-html and those with a line number after the path, are
	// counted apart, up to as many again, so that they never leave out an import. Which of those count is known only at
	// the end, so a run looks at no more once it holds 16 times as many.
	MaxEdges int `json:"max_edges"`
	// MaxIgnoreBytes is how many bytes of .gitignore files, in total, the built-in matcher compiles in one run
	// (4,194,304). Each real .gitignore counts once, however many paths links give it; one that applies nothing, and
	// InfoExclude and GlobalExcludes, count nothing, and so does every file when Disable or a Matcher is set. A
	// .gitignore's compiled rules are held for the whole run, at about 24 bytes of memory for each of its bytes, so
	// hooks on a tight budget may lower this. The .gitignore that would take the total past it is not applied, and the
	// walk stops there, as at MaxEntries, with a limit-reached notice that marks the run incomplete.
	MaxIgnoreBytes int64 `json:"max_ignore_bytes"`
	// MaxIgnoreSteps is how many steps of matching ignore patterns one run takes (200,000,000): one for each pattern tried
	// against a path, InfoExclude and GlobalExcludes included, and more where a pattern with wildcards has to be compared
	// further. 900 patterns in one .gitignore over 200,000 entries stay below it. A step took 5 to 30 nanoseconds where it was
	// measured, and up to about 120 with patterns and paths made to be slow, so a run that uses them all takes from about a
	// second to more than 20; set a deadline to end one sooner. At the step
	// past it the walk stops, as at MaxEntries, with a limit-reached notice that names the ignore file that took the most and
	// marks the run incomplete. From then on no finding blocks because a file is missing, since the run cannot tell whether
	// git ignores it; an import that is surely past the last hop still blocks, missing or not. The count depends only on the tree and the patterns, and a Matcher counts nothing.
	MaxIgnoreSteps int `json:"max_ignore_steps"`
	// MaxApplyToBytes is how many bytes facts.apply_to may hold (1,048,576), counted as encoding/json writes each
	// entry, compactly, in path order. Each entry costs about its path and values again in the report, links to one file
	// included, so hooks on a tight budget may lower this. The entry that would pass it and every one after it are
	// written with no values and left_out set, with one limit-reached notice that marks the run incomplete; the walk
	// and the checks go on.
	MaxApplyToBytes int64 `json:"max_apply_to_bytes"`
	// MaxRulePathsBytes is how many bytes facts.rule_paths may hold (1,048,576), counted and cut as MaxApplyToBytes counts
	// and cuts facts.apply_to.
	MaxRulePathsBytes int64 `json:"max_rule_paths_bytes"`
	// MaxRelatedLocations is how many other paths at which an agent loads the same file one finding lists in
	// related_locations (16). They are ways that one file is reached, not other things to fix, so the rest are counted
	// in the finding's related_locations_left_out and the run stays complete. The report grows linearly with it. It caps
	// a custom finding's related_locations the same way.
	MaxRelatedLocations int `json:"max_related_locations"`
	// MaxFindingsPerRule is how many findings one custom rule, noshow/broken-reference, noshow/broken-claude-mention, or
	// a rule about the frontmatter of rules and Copilot instruction files may add to the report (1,000). The rule's
	// findings that meet the contract are kept in the report's order up to it, and the rest are left out with one
	// limit-reached notice that names the rule and counts them, which marks the run incomplete. A custom finding's
	// RelatedLocations are also cut to MaxRelatedLocations, the rest counted in its RelatedLocationsLeftOut. For
	// noshow/broken-claude-mention it also bounds the notices of mentions that lead outside the repository.
	MaxFindingsPerRule int `json:"max_findings_per_rule"`
	// MaxReferences is how many reference lookups noshow/broken-reference makes in one run (20,000): each link or
	// frontmatter reference, web addresses included, counts once for each folder it is looked for from, which is once
	// for most, counted file by file in path order. A reference that would take the count past the limit is not
	// decided and stops the rule, with one limit-reached notice at its file, which marks the run incomplete; the other
	// checks go on.
	MaxReferences int `json:"max_references"`
}
