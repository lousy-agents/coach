package doctor

import (
	"context"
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

// IsAgentFile and IsAgentPathOrAbove are the spec's agent-file tests for one path, which the reference walker of the
// differential spec uses with full paths, never with the walk's agent contexts.
func IsAgentFile(path string) bool { return mustBuiltinSpec().isAgentFile(path) }

func IsAgentPathOrAbove(path string) bool { return mustBuiltinSpec().isAgentPathOrAbove(path) }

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
