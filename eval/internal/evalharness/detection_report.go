package evalharness

// The results of a fixture and of a rule in the detection table.
const (
	detectionPass       = "pass"
	detectionFail       = "fail"
	detectionMiss       = "miss"
	detectionNowCovered = "now_covered"
)

// The status of a rule: whether a fixture holds an expectation for it.
const (
	ruleCovered    = "covered"
	ruleKnownMiss  = "known_miss"
	ruleNotCovered = "not_covered"
)

type detectionConfiguration struct {
	Policy string `json:"policy"`
	Scan   string `json:"scan"`
}

type detectionCoachInfo struct {
	Version       string                 `json:"version"`
	Configuration detectionConfiguration `json:"configuration"`
}

type detectionFixtureReport struct {
	ID       string `json:"id"`
	Source   string `json:"source"`
	Language string `json:"language"`
	// BaseSHA, MutatedSHA, BaseFP and Mutated are those of a seeded fixture; a pack fixture has none of them, since it
	// has no base and mutated comparison.
	BaseSHA    string            `json:"base_sha,omitempty"`
	MutatedSHA string            `json:"mutated_sha,omitempty"`
	Result     string            `json:"result"`
	Detail     string            `json:"detail,omitempty"`
	BaseFP     *[]string         `json:"coach_base_fp,omitempty"`
	Mutated    []observedFinding `json:"actual,omitempty"`
	// Variants is the result of each variant of a pack fixture.
	Variants map[string]string `json:"variants,omitempty"`
}

type detectionRuleReport struct {
	RuleID      string `json:"rule_id"`
	Source      string `json:"source"`
	Status      string `json:"status"`
	Reason      string `json:"reason"`
	Fire        int    `json:"fire"`
	MustNotFire int    `json:"must_not_fire"`
	KnownMiss   int    `json:"known_miss"`
	Contested   int    `json:"contested"`
	Result      string `json:"result,omitempty"`
}

type detectionSummary struct {
	Pass            int      `json:"pass"`
	Fail            int      `json:"fail"`
	RulesCovered    int      `json:"rules_covered"`
	RulesNotCovered []string `json:"rules_not_covered"`
}

// noRuleEntry is an anti-pattern that no rule of the CLI contract claims: a known miss whose fixture names no rule.
type noRuleEntry struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

type detectionTable struct {
	Coach    detectionCoachInfo       `json:"coach"`
	Fixtures []detectionFixtureReport `json:"fixtures"`
	Rules    []detectionRuleReport    `json:"rules"`
	// WithoutRule lists the anti-patterns no rule claims, apart from the rules: they are in no rule's count and are not dropped.
	WithoutRule []noRuleEntry `json:"anti_patterns_without_rule"`
	// SkippedCacheEntries counts the cache entries of another kind, which are not detection fixtures and are left out.
	SkippedCacheEntries int              `json:"skipped_cache_entries,omitempty"`
	Summary             detectionSummary `json:"summary"`
}
