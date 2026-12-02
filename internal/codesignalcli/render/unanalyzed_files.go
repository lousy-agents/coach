package render

import (
	"fmt"
	"sort"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// unanalyzedFiles sorts the changed files that have a diagnostic by what happened to them. A file in a language Coach
// does not analyse was not skipped, so it does not qualify the verdict, while a supported file that was empty, binary,
// too large or only partly parsed was, and each of those is told apart because they ask a reader for different things.
type unanalyzedFiles struct {
	unsupported []string
	empty       []string
	binary      []string
	tooLarge    []string
	syntax      []string
	base        baseUnanalyzed
	// other counts the files that are not analysed for a reason this list has no name for, which keep the generic
	// "N paths were not analyzed".
	other int
}

const pathsListedBeforeMore = 5

func classifyUnanalyzed(report *codesignal.Report) unanalyzedFiles {
	head, base := pathsByKind{}, pathsByKind{}
	for _, diagnostic := range report.Diagnostics {
		if diagnostic.Path == "" {
			continue
		}
		if kind, isBase := strings.CutPrefix(diagnostic.Kind, "base_"); isBase {
			base.add(kind, diagnostic.Path)
		} else {
			head.add(diagnostic.Kind, diagnostic.Path)
		}
	}
	files := unanalyzedFiles{
		unsupported: sortedPaths(head.union(base, "unsupported_language")),
		empty:       sortedPaths(head["empty_content"]),
		binary:      sortedPaths(head["binary_content"]),
		tooLarge:    sortedPaths(head["file_too_large"]),
		syntax:      sortedPaths(head["syntax_errors"]),
		base:        classifyBase(base),
	}
	named := len(files.unsupported) + len(files.empty) + len(files.binary) + len(files.tooLarge)
	files.other = max(report.Summary.FilesUnanalyzed-named, 0)
	return files
}

func sortedPaths(set map[string]bool) []string {
	paths := make([]string, 0, len(set))
	for path := range set {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

// qualifiesVerdict is whether a counted path has no kind this list names. An empty, binary, too large or partly parsed
// file has a diagnostic that is not on the informational list, which qualifies the verdict by itself; a path that is
// counted without one, and a kind with no name here, must not read as an all-clear either.
func (files unanalyzedFiles) qualifiesVerdict() bool { return files.other > 0 }

// causes are the sentences that say what was left out of the analysis, one per kind of file.
func (files unanalyzedFiles) causes() []string {
	var causes []string
	causes = appendKind(causes, files.empty, "empty file was not analyzed", "empty files were not analyzed")
	causes = withNextStep(causes, files.empty, ": add content to it or delete it", ": add content to them or delete them")
	causes = appendKind(causes, files.binary, "binary file was not analyzed", "binary files were not analyzed")
	causes = appendKind(causes, files.tooLarge, "file was too large to analyze", "files were too large to analyze")
	causes = appendKind(causes, files.syntax, "file has a syntax error and was analyzed only in part", "files have a syntax error and were analyzed only in part")
	causes = append(causes, files.base.causes()...)
	if files.other > 0 {
		causes = append(causes, pathCountClause(files.other))
	}
	return causes
}

// withNextStep ends the sentence appendKind just added for paths with what a reader can do about it. It adds nothing
// when there were no paths, and so no sentence to end.
func withNextStep(causes, paths []string, one, many string) []string {
	switch len(paths) {
	case 0:
		return causes
	case 1:
		causes[len(causes)-1] += one
	default:
		causes[len(causes)-1] += many
	}
	return causes
}

func appendKind(causes, paths []string, one, many string) []string {
	switch len(paths) {
	case 0:
		return causes
	case 1:
		return append(causes, fmt.Sprintf("1 %s (%s)", one, terminalList(paths, "")))
	}
	return append(causes, fmt.Sprintf("%d %s (%s)", len(paths), many, namedPaths(paths)))
}

// unsupportedLine is the true statement about files in a language Coach does not analyse, which is not a gap in the
// analysis and so is not in the verdict.
func (files unanalyzedFiles) unsupportedLine() string {
	switch len(files.unsupported) {
	case 0:
		return ""
	case 1:
		return "1 changed file is not in a language Coach analyzes: " + terminalList(files.unsupported, "")
	}
	return fmt.Sprintf("%d changed files are not in a language Coach analyzes: %s", len(files.unsupported), namedPaths(files.unsupported))
}

func namedPaths(paths []string) string {
	if len(paths) <= pathsListedBeforeMore {
		return terminalList(paths, ", ")
	}
	return fmt.Sprintf("%s and %d more", terminalList(paths[:pathsListedBeforeMore], ", "), len(paths)-pathsListedBeforeMore)
}

func renderUnsupportedLine(b *strings.Builder, files unanalyzedFiles) {
	if line := files.unsupportedLine(); line != "" {
		b.WriteString(line + "\n")
	}
}
