package findingmatch

import (
	"regexp"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// Finding is one problem a review reported. Line is 0 when the review named none.
type Finding struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Category string `json:"category"`
	Sentence string `json:"sentence"`
}

// Rules are the protocol's fixed tables: the category each Coach rule gets, and the categories each class accepts.
type Rules struct {
	CoachRuleCategory  map[string]string   `json:"coach_rule_to_category"`
	AcceptedCategories map[string][]string `json:"accepted_categories"`
}

// MarkKind says what a finding turned out to be about.
type MarkKind string

const (
	Matched     MarkKind = "matched"
	PreExisting MarkKind = "pre_existing"
	// Unconfirmed is a finding about nothing the study knows of, which does not mean that it is false.
	Unconfirmed MarkKind = "unconfirmed"
)

// Mark is the decision on one finding. Problem and CategoryAgrees are set only for a match.
type Mark struct {
	Kind           MarkKind
	Problem        string
	CategoryAgrees bool
}

// place is one site as it stands in the reviewed tree. A pre-existing problem's place has no problem ID.
type place struct {
	path, symbol   string
	span           Span
	found          bool
	problem, class string
}

// Match marks each finding, in order. A finding matches a problem when it is in the same file and on a line of one of
// the problem's sites. One without a line matches when its sentence names the site's symbol. A planted problem goes
// before a pre-existing one. Where the author's edits made sites overlap, the problem whose class accepts the category
// goes first, and then the shorter site.
func Match(rules Rules, key evalmanifest.ReviewKey, located Located, findings []Finding) []Mark {
	planted, preExisting := placesOf(key, located)
	marks := make([]Mark, 0, len(findings))
	for _, finding := range findings {
		marks = append(marks, mark(rules, planted, preExisting, finding))
	}
	return marks
}

func placesOf(key evalmanifest.ReviewKey, located Located) (planted, preExisting []place) {
	for _, problem := range key.Problems {
		for _, site := range problem.Sites {
			span, found := located(site.Path, Span{site.StartLine, site.EndLine})
			planted = append(planted, place{site.Path, site.Symbol, span, found, problem.ID, problem.Class})
		}
	}
	for _, site := range key.PreExisting {
		span, found := located(site.Path, Span{site.StartLine, site.EndLine})
		preExisting = append(preExisting, place{path: site.Path, symbol: site.Symbol, span: span, found: found})
	}
	return planted, preExisting
}

func mark(rules Rules, planted, preExisting []place, finding Finding) Mark {
	var best *place
	agrees := false
	for i := range planted {
		candidate := &planted[i]
		if !candidate.holds(finding) {
			continue
		}
		accepted := slices.Contains(rules.AcceptedCategories[candidate.class], finding.Category)
		if best == nil || accepted && !agrees || accepted == agrees && candidate.span.length() < best.span.length() {
			best, agrees = candidate, accepted
		}
	}
	switch {
	case best != nil:
		return Mark{Kind: Matched, Problem: best.problem, CategoryAgrees: agrees}
	case slices.ContainsFunc(preExisting, func(p place) bool { return p.holds(finding) }):
		return Mark{Kind: PreExisting}
	}
	return Mark{Kind: Unconfirmed}
}

func (p place) holds(finding Finding) bool {
	if finding.File != p.path || !p.found {
		return false
	}
	if finding.Line == 0 {
		return names(finding.Sentence, p.symbol)
	}
	return p.span.Start <= finding.Line && finding.Line <= p.span.End
}

func (s Span) length() int { return s.End - s.Start }

// names says whether the sentence has the symbol as a word of its own. Of Type.Method, the method alone is enough.
func names(sentence, symbol string) bool {
	_, method, qualified := strings.Cut(symbol, ".")
	if qualified && !strings.Contains(symbol, "/") && containsWord(sentence, method) {
		return true
	}
	return containsWord(sentence, symbol)
}

func containsWord(sentence, word string) bool {
	return regexp.MustCompile(`(?:^|[^0-9A-Za-z_])` + regexp.QuoteMeta(word) + `(?:$|[^0-9A-Za-z_])`).MatchString(sentence)
}

// GapRate is the share of the key's planted problems that no finding reported, and false for a key without problems.
// Findings on one problem count once. With requireCategory, a finding whose category the problem's class does not
// accept reports nothing.
func GapRate(key evalmanifest.ReviewKey, marks []Mark, requireCategory bool) (float64, bool) {
	if len(key.Problems) == 0 {
		return 0, false
	}
	reported := map[string]bool{}
	for _, mark := range marks {
		if mark.Kind == Matched && (mark.CategoryAgrees || !requireCategory) {
			reported[mark.Problem] = true
		}
	}
	return float64(len(key.Problems)-len(reported)) / float64(len(key.Problems)), true
}
