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
	ID         string            `json:"id"`
	Language   string            `json:"language"`
	BaseSHA    string            `json:"base_sha"`
	MutatedSHA string            `json:"mutated_sha"`
	Result     string            `json:"result"`
	Detail     string            `json:"detail,omitempty"`
	BaseFP     []string          `json:"coach_base_fp"`
	Mutated    []observedFinding `json:"actual"`
}

type detectionRuleReport struct {
	RuleID      string `json:"rule_id"`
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

type detectionTable struct {
	Coach    detectionCoachInfo       `json:"coach"`
	Fixtures []detectionFixtureReport `json:"fixtures"`
	Rules    []detectionRuleReport    `json:"rules"`
	Summary  detectionSummary         `json:"summary"`
}
