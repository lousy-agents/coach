package noshow

import (
	"context"
	"io/fs"
	"runtime"
	"slices"
)

// These names exist only in tests, so the acceptance specs can reach the spec data without widening the public API.
var (
	SpecFiles        = specFiles
	BuiltinSpec      = builtinSpec
	ParseSpecVersion = parseSpecVersion
)

type SpecData = specData

// LoadSpec decodes the spec files under spec/ in a tree a spec builds.
var LoadSpec = loadSpec

// DecodeStrict decodes body as the spec decoder does, refusing unknown fields, repeated or non-snake_case keys and
// trailing data.
var DecodeStrict = decodeStrict

// SpecFileNames lists the files under spec/ the decoder reads.
func SpecFileNames() []string {
	names := make([]string, 0, len(specFileOrder))
	for _, file := range specFileOrder {
		names = append(names, file.name)
	}
	return names
}

type (
	SpecCriterion = criterion
	SpecHarness   = harnessFootprint
	SpecLocation  = catalogLocation
)

// AgentFileUnder reports whether dir/name is an agent file, and whether the same name is one below the agent context
// that stands for dir, which must agree for every name.
func AgentFileUnder(dir, name string) (bool, bool) {
	spec := mustBuiltinSpec()
	return spec.isAgentFile(dir + "/" + name), spec.isAgentFile(spec.agentContext(dir) + "/" + name)
}

// ContextsUnder reports, for dir/name, the agent context of the path itself and the one a copy works out from dir's
// context, which must be equal, and whether each is at or above an agent path, which must agree.
func ContextsUnder(dir, name string) (direct, derived string, above, aboveFromContext bool) {
	spec := mustBuiltinSpec()
	contexts := newAgentContexts(spec)
	derived = contexts.child(contexts.of(dir), name)
	return contexts.of(dir + "/" + name), derived, spec.isAgentPathOrAbove(dir + "/" + name),
		spec.isAgentPathOrAbove(contexts.of(dir) + "/" + name)
}

// RunCountingWork runs in and returns, with the report, how many steps the walk took beyond its FS calls: link
// segments resolved, entries walked and copied, and edges the searches behind links followed. Specs check that this
// grows with the tree rather than timing the run, so they hold on a loaded machine (review round 4, R4-M2).
func RunCountingWork(ctx context.Context, in Input) (Report, int, error) {
	var a analyzer
	return a.runCounting(ctx, in)
}

// QuietLink is a link inside a copy that the run judged quiet: the first path it was asked at, and its target.
type QuietLink struct{ Path, Target string }

// RunHearingQuiet runs in and returns, with the report, each link a copy judged quiet and so did not follow
// (consensus panel Q18, rule 12).
func RunHearingQuiet(ctx context.Context, in Input) (Report, []QuietLink, error) {
	var a analyzer
	var quiet []QuietLink
	report, _, err := a.runHearing(ctx, in, func(path, target string) {
		quiet = append(quiet, QuietLink{Path: path, Target: target})
	})
	return report, quiet, err
}

// IsAgentFile and MayHoldAgentFiles are the spec's agent-file tests for one path, which the reference walker of the
// differential spec uses with full paths, never with the walk's agent contexts.
func IsAgentFile(path string) bool { return mustBuiltinSpec().isAgentFile(path) }

// MayHoldAgentFiles is the spec's test for an entry not read that could be or hold an agent file: an ignored one gets an
// ignored-agent-file notice, and a dangling link that is one leaves the run incomplete. file is false for a folder or a
// link (review rounds 1 and 2).
func MayHoldAgentFiles(path string, file bool) bool {
	shape := shapeLink
	if file {
		shape = shapeFile
	}
	return mustBuiltinSpec().mayHoldAgentFiles(path, shape)
}

// SkipsName reports whether the spec skips a folder named name inside a folder named parent.
func SkipsName(parent, name string) bool {
	skips := mustBuiltinSpec().Skips
	if slices.Contains(skips.DirectoryNames, name) {
		return true
	}
	return slices.ContainsFunc(skips.ParentChildDirectories, func(pair parentChildDirectory) bool {
		return pair.Parent == parent && pair.Child == name
	})
}

// AncestorIgnored reports whether path is ignored, reading only the .gitignore files in the folders above it, as a
// scoped run does (DR-21).
func AncestorIgnored(fsys fs.FS, ignore IgnoreInput, path string, isDir bool) bool {
	ignored, _, _ := AncestorVerdict(fsys, ignore, Limits{}, path, isDir)
	return ignored
}

// AncestorVerdict is a scoped run's whole answer for path under limits: the verdict, whether a run could stand on it, and
// the notices the walk would have given on the way (review round 1, M3).
func AncestorVerdict(fsys fs.FS, ignore IgnoreInput, limits Limits, path string, isDir bool) (ignored, known bool, notices []Notice) {
	spec := mustBuiltinSpec()
	w := newWalker(context.Background(), fsys, appliedLimits(limits, spec.Limits.Defaults), withoutSkips(spec))
	w.ignore = newIgnoreState(ignore, w.step, w.spendOnIgnore)
	w.scope = newRunScope([]string{path})
	folder := w.folderFor(folderOf(path))
	switch {
	case folder.ignored || folder.state == lookedIgnored:
		ignored = true
	case folder.state == lookedOpen:
		ignored = w.ignored(folder.ignore, path, isDir)
	}
	isIncomplete := func(n Notice) bool { return n.Incomplete }
	known = (ignored || folder.state == lookedOpen) && !w.stopped && !slices.ContainsFunc(w.notices, isIncomplete)
	return ignored, known, w.notices
}

// withoutSkips returns spec for a run that enters every folder, since the checks ask about paths where no walk goes.
func withoutSkips(spec specData) specData {
	spec.Skips.DirectoryNames, spec.Skips.ParentChildDirectories = nil, nil
	return spec
}

// IgnoreVerdict is what the walk or a copy decided about one path's ignore rules.
type IgnoreVerdict struct {
	Path           string
	IsDir, Ignored bool
}

// RunHearingIgnore runs in and returns, with the report, every ignore verdict the walk and the copies reached, so a
// spec can compare each with ancestor-only loading (consensus panel round 8, Q19 point 6).
func RunHearingIgnore(ctx context.Context, in Input) (Report, []IgnoreVerdict, error) {
	var a analyzer
	var verdicts []IgnoreVerdict
	report, _, err := a.runListening(ctx, in, hearing{onVerdict: func(path string, isDir, ignored bool) {
		verdicts = append(verdicts, IgnoreVerdict{Path: path, IsDir: isDir, Ignored: ignored})
	}})
	return report, verdicts, err
}

// IgnoredByOwnFile reports whether a folder's own .gitignore, holding content, ignores its entry name, as the search
// behind links decides it (consensus panel round 8, Q19 point 5).
func IgnoredByOwnFile(content []byte, name string, isDir bool) bool {
	own := ignoreList{ignoreRules: parseIgnoreFile(".gitignore", content, nil)}
	p, found := own.lastMatch(name, isDir, &ignoreMatching{})
	return found && !p.negative
}

// RunMeasuringHeld runs in and returns, with the report, the heap still in use, after a collection, once the walk has
// finished and while the run still holds every .gitignore's compiled rules (review round 5, R5-M1).
func RunMeasuringHeld(ctx context.Context, in Input) (Report, uint64, error) {
	var a analyzer
	var held uint64
	report, _, err := a.runListening(ctx, in, hearing{onWalked: func() {
		var stats runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&stats)
		held = stats.HeapAlloc
	}})
	return report, held, err
}

// ApplyToEntryBytes is how many bytes the run charges an entry of facts.apply_to or facts.rule_paths against its limit.
var ApplyToEntryBytes = patternsEntryBytes

// LongestUncountedCompile compiles line as one .gitignore pattern and returns the most bytes the compiler read past
// what it had counted as work when a step of that work was taken, or when it finished: how far a long token runs
// before the run can look at its context (review round 6, R6-M1).
func LongestUncountedCompile(line string) int {
	var compiler *patternCompiler
	counted, longest := 0, 0
	read := readCounter{step: func() bool {
		longest = max(longest, compiler.counted-counted)
		counted = compiler.counted
		return true
	}}
	rules := ignoreRules{content: line}
	compiler = &patternCompiler{rules: &rules, sets: map[byteSet]int32{}, read: &read}
	compiler.pattern(line, 0)
	return max(longest, compiler.counted-counted)
}

// HarnessOf is the library's own answer to which harness a file belongs to, which the specs pin to the reference
// model of the spec's rule.
func HarnessOf(file string) string { return mustBuiltinSpec().harnessOf(file) }

// CompareFindings is the report's order of findings: negative when a comes before b (AC-2.6, OQ-19).
func CompareFindings(a, b Finding) int { return compareFindings(a, b) }

// RunHoldingReferences runs in and returns, with the report, the most references noshow/broken-reference held at once
// for files read before their turn.
func RunHoldingReferences(in Input) (Report, int) {
	var a analyzer
	most := 0
	report, _, err := a.runListening(context.Background(), in, hearing{onHold: func(count int) { most = max(most, count) }})
	if err != nil {
		panic(err)
	}
	return report, most
}

// KeptMissing is what the run still remembers of paths with nothing there when its checks end: how many it holds, and
// the bytes of those in each of its two maps, why a path is missing and that it is.
type KeptMissing struct{ Paths, FateBytes, KnownBytes int }

// RunKeepingMissing runs in and returns, with the report, what it remembers of paths with nothing there.
func RunKeepingMissing(in Input) (Report, KeptMissing) {
	var a analyzer
	kept := KeptMissing{}
	report, _, err := a.runListening(context.Background(), in, hearing{onChecked: func(w *walker) { kept = keptMissing(w) }})
	if err != nil {
		panic(err)
	}
	return report, kept
}

func keptMissing(w *walker) KeptMissing {
	kept := KeptMissing{Paths: len(w.references.fates)}
	for path := range w.references.fates {
		kept.FateBytes += len(path)
	}
	for path, fact := range w.known {
		if fact.reason == ReasonNotExist {
			kept.Paths++
			kept.KnownBytes += len(path)
		}
	}
	return kept
}

// MayMarkIncomplete reports whether some notice of code has incomplete as its value.
func MayMarkIncomplete(code NoticeCode, incomplete bool) bool {
	return code == NoticeHarnessBehaviorUnverified || newNotice(code, ".", NoticeDetail{}).Incomplete == incomplete || newNotice(code, ".", NoticeDetail{HarnessLoads: true}).Incomplete == incomplete ||
		newNotice(code, ".", NoticeDetail{Reason: ReasonNotRegular}).Incomplete == incomplete
}

// The bounds on a finding's strings, which the report's JSON Schema repeats.
const (
	MaxRuleTextBytes       = maxRuleTextBytes
	MaxRepositoryTextBytes = maxRepositoryTextBytes
	MaxRuleIDBytes         = maxRuleIDBytes
	EdgeTypeHardImport     = edgeTypeHardImport
)

var (
	WellFormedRuleID = wellFormedRuleID
	ValidFindingPath = validFindingPath
	// ContractBreaks names the report fields of a custom rule's finding that break the finding contract.
	ContractBreaks = contractBreaks
)

// IgnoreSourceNames are the values inputs.ignore_sources can hold.
func IgnoreSourceNames() []string {
	return []string{ignoreSourceGitignoreFiles, ignoreSourceInfoExclude, ignoreSourceGlobalExcludes, ignoreSourceCallerMatcher}
}

// RunCountingIgnoreSteps runs in and returns, with the report, how many steps the built-in checks and the walk before them
// spent on matching ignore patterns, which max_ignore_steps bounds.
func RunCountingIgnoreSteps(ctx context.Context, in Input) (Report, int, error) {
	var a analyzer
	steps := 0
	report, _, err := a.runListening(ctx, in, hearing{onChecked: func(w *walker) { steps = w.ignoreWork.steps }})
	return report, steps, err
}
