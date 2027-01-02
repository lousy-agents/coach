package reviewrecords

import (
	"slices"
	"time"
)

// Record is the raw record of one author session or one arm of a block. raw_record.schema.json describes every field.
type Record struct {
	SchemaVersion string              `json:"schema_version"`
	RunID         string              `json:"run_id"`
	Phase         string              `json:"phase"`
	Protocol      Protocol            `json:"protocol"`
	BlockID       string              `json:"block_id"`
	Step          string              `json:"step"`
	Reviewer      *string             `json:"reviewer"`
	Repeat        int                 `json:"repeat"`
	Attempt       int                 `json:"attempt"`
	Task          Task                `json:"task"`
	Versions      Versions            `json:"versions"`
	StartedAt     time.Time           `json:"started_at"`
	EndedAt       time.Time           `json:"ended_at"`
	Exit          Exit                `json:"exit"`
	Processes     []Process           `json:"processes"`
	Trees         []Tree              `json:"trees"`
	Findings      Measured[[]Finding] `json:"findings"`
}

type Protocol struct {
	ID     string `json:"id"`
	SHA256 string `json:"sha256"`
}

type Task struct {
	ID       string `json:"id"`
	Language string `json:"language"`
	Origin   string `json:"origin"`
	Source   string `json:"source"`
	SHA256   string `json:"sha256"`
	// Rules is "absent" when the project in the task had no written rules, and empty otherwise.
	Rules string `json:"rules,omitempty"`
}

// Versions are what the trial ran with. The credential's identity is fixed too, but never recorded, because it
// is an account identifier.
type Versions struct {
	Coach            CoachBuild        `json:"coach"`
	HookScriptSHA256 string            `json:"hook_script_sha256"`
	TypeScript       string            `json:"typescript"`
	Solver           Solver            `json:"solver"`
	Isolation        string            `json:"isolation"`
	ImageSHA256      string            `json:"image_sha256"`
	GeneratorVersion string            `json:"generator_version"`
	Prompts          map[string]string `json:"prompts"`
}

type CoachBuild struct {
	Version      string `json:"version"`
	Commit       string `json:"commit"`
	BinarySHA256 string `json:"binary_sha256"`
}

type Solver struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Model   string `json:"model"`
	Effort  string `json:"effort"`
}

type Exit struct {
	Reason string          `json:"reason"`
	Code   Measured[int64] `json:"code"`
}

// PromptCacheGapMS is nil in a process that starts a fresh session. ExpectedHookRuns is a pointer so that a number
// nobody set does not encode as zero.
type Process struct {
	Role             string           `json:"role"`
	StartedAt        time.Time        `json:"started_at"`
	EndedAt          time.Time        `json:"ended_at"`
	Exit             Exit             `json:"exit"`
	Turns            Measured[int64]  `json:"turns"`
	PromptCacheGapMS *Measured[int64] `json:"prompt_cache_gap_ms"`
	Usage            []ModelUsage     `json:"usage"`
	Calls            []Call           `json:"calls"`
	ExpectedHookRuns *int             `json:"expected_hook_runs"`
	CoachRuns        []CoachRun       `json:"coach_runs"`
}

type Tokens struct {
	UncachedInput Measured[int64] `json:"uncached_input"`
	CacheWrite    Measured[int64] `json:"cache_write"`
	CacheWrite1h  Measured[int64] `json:"cache_write_1h"`
	CacheRead     Measured[int64] `json:"cache_read"`
	Output        Measured[int64] `json:"output"`
}

// ModelUsage keeps both of the CLI's totals instead of their difference, so that a reader can check the subtraction.
type ModelUsage struct {
	Model         string `json:"model"`
	SessionTotal  Tokens `json:"session_total"`
	BeforeProcess Tokens `json:"before_process"`
}

type Call struct {
	At     time.Time `json:"at"`
	Model  string    `json:"model"`
	Agent  string    `json:"agent"`
	Tokens Tokens    `json:"tokens"`
}

type CoachRun struct {
	Trigger    string          `json:"trigger"`
	StartedAt  time.Time       `json:"started_at"`
	DurationMS Measured[int64] `json:"duration_ms"`
	ExitCode   Measured[int64] `json:"exit_code"`
	Output     string          `json:"output"`
}

type Tree struct {
	At     string `json:"at"`
	SHA256 string `json:"sha256"`
	Diff   string `json:"diff"`
}

// Finding is one line of the findings list exactly as the reviewer wrote it, so that a malformed line is kept too.
type Finding struct {
	At   time.Time `json:"at"`
	Text string    `json:"text"`
}

// HookStarted is when the hook first ran in the process, and false when it never did.
func (p Process) HookStarted() (time.Time, bool) {
	var first time.Time
	for _, run := range p.CoachRuns {
		if run.Trigger == "hook" && (first.IsZero() || run.StartedAt.Before(first)) {
			first = run.StartedAt
		}
	}
	return first, !first.IsZero()
}

// HookRan says whether the hook ran in any process of the record.
func (r Record) HookRan() bool {
	return slices.ContainsFunc(r.Processes, func(p Process) bool { _, ran := p.HookStarted(); return ran })
}
