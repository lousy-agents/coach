package projectmodel

import "path"

// The rule (#1065, the owner's ruling on #1031 row 3): a first-party source in scope that the project's source resolver
// did not list makes the model incomplete. The only resolver today is a tsconfig, which the sidecar reads, and it
// reports what it left out as each root's UnlistedPaths. Everything that decides which of those count lives here, so a
// second resolver fills the same paths and reuses the rule.

// sourceScope is what the requested scan scope makes a first-party source. testOnly is the classifier for test files
// (#281), decided before and independently of any resolver. includesTests is --scope all: under production a test file
// is out of scope, so its absence is not a gap.
type sourceScope struct {
	testOnly      func(path string) bool
	includesTests bool
	// hides says whether a directory name hides everything below it from coverage. Each language passes its own
	// toolchain's list: what one language's tool skips is not skipped for the other. nil hides nothing.
	hides func(name string) bool
	// roots are the declared roots a Go source is judged under; a TypeScript source arrives with its own root.
	roots []string
}

// rootHolding is the declared root that holds p, the longest when several do, or the repository root when none is
// declared: the directories of the root itself and above it are not judged for hidden directories.
func (s sourceScope) rootHolding(p string) string {
	holder := "."
	for _, root := range s.roots {
		root = path.Clean(root)
		if root != "." && withinRoot(root, p) && (holder == "." || len(root) > len(holder)) {
			holder = root
		}
	}
	return holder
}

func (s sourceScope) isTest(p string) bool { return s.testOnly != nil && s.testOnly(p) }

func (s sourceScope) inScope(p string) bool { return s.includesTests || !s.isTest(p) }

// countsAsSource is whether a path is a first-party source in scope: not a declaration file, not under a directory the
// language's toolchain skips, and not a test file the scope leaves out. The test classifier is a path predicate that
// does not look at directories, so a test file under any directory is decided by the scope unless that directory is one
// the toolchain skips.
func (s sourceScope) countsAsSource(root, p string) bool {
	return !isDeclarationFile(p) && !s.underHiddenDirectory(root, p) && s.inScope(p)
}

func (s sourceScope) underHiddenDirectory(root, p string) bool {
	return s.hides != nil && underDirectoryNamed(root, p, s.hides)
}

// SourceResolverConfigs is how many configurations the scan's source resolvers found. It is the one place that maps a
// resolver's own count to this rule, so a second resolver adds its count here and no caller changes. Zero means no
// resolver opened anything: every source is then unlisted, the resolver's own "none found" cause (`ts_no_project_config`
// today) already says so, and the unlisted causes stay silent. That state is never folded into "unlisted".
func SourceResolverConfigs(counts map[string]int) int {
	return counts["tsconfig_count"]
}

func sourceResolverOpened(counts map[string]int) bool { return SourceResolverConfigs(counts) > 0 }

// firstPartyUnlisted returns scopes with each root's unlisted paths narrowed to the first-party sources in scope. It
// copies a scope it changes, because the caller's slice is the sidecar response's.
func firstPartyUnlisted(scopes []RootScope, rules sourceScope) []RootScope {
	narrowed := make([]RootScope, len(scopes))
	for i, scope := range scopes {
		narrowed[i] = scope
		narrowed[i].UnlistedPaths = narrowedTo(scope.UnlistedPaths, func(p string) bool {
			return rules.countsAsSource(scope.Root, p)
		})
	}
	return narrowed
}

func narrowedTo(paths []string, keep func(path string) bool) []string {
	var kept []string
	for _, p := range paths {
		if keep(p) {
			kept = append(kept, p)
		}
	}
	return kept
}
