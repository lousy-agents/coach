package doctor

import "strings"

// isExcused reports whether one of the paths a reference names is missing for a reason that makes the reference no
// mistake: it lies in a folder the walk skips by name, such as node_modules; an ignore rule matches it, as for a build's
// output; or it lies in a submodule, which a clone leaves empty (AC-10.2).
//
// An ignore file that lists what it keeps, such as * and then !*.md, matches docs/a.md#setup but not docs/a.md. So what
// a rule says of any other reading does not count once a rule keeps the plain one (review round 2, R2-L2). missing holds
// the paths tried from one folder.
func (w *walker) isExcused(missing []missingPath) bool {
	ignored, kept := false, false
	for _, path := range missing {
		switch fate := w.fateOf(path); {
		case fate == missingExcused, fate == missingIgnored && path.plain:
			return true
		case fate == missingIgnored:
			ignored = true
		case fate == missingKept && path.plain:
			kept = true
		}
	}
	return ignored && !kept
}

// fateOf decides each path once while it is remembered. A caller's matcher gives no reason for its answer, so it is asked
// about the plain reading alone.
func (w *walker) fateOf(missing missingPath) missingFate {
	if w.ignore.mode == ignoreCaller && !missing.plain {
		return w.fateBeside(missingUnexplained, missing.at)
	}
	fate, decided := w.references.fates[missing.at]
	if !decided {
		fate = w.fateBeside(w.ignoreFateOf(missing.at), missing.at)
		w.rememberFate(missing.at, fate)
	}
	return fate
}

// fateBeside returns fate, which is what the ignore rules say of target, unless something else excuses it.
func (w *walker) fateBeside(fate missingFate, target string) missingFate {
	if fate != missingIgnored && (w.isBelowSkipped(target) || w.inSubmodule(target)) {
		return missingExcused
	}
	return fate
}

// isBelowSkipped reports a path at or below a folder the walk does not enter because of its name (consensus panel round
// 18, Q8).
func (w *walker) isBelowSkipped(target string) bool {
	parent := "."
	for start := 0; start <= len(target); {
		end := segmentEnd(target, start)
		if w.skipped(parent, target[start:end]) {
			return true
		}
		parent, start = target[:end], end+1
	}
	return false
}

// segmentEnd returns where the path segment that starts at start ends.
func segmentEnd(target string, start int) int {
	if slash := strings.IndexByte(target[start:], '/'); slash >= 0 {
		return start + slash
	}
	return len(target)
}
