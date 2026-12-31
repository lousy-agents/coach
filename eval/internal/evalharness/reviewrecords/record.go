package reviewrecords

import "time"

// Record is the raw record of one author session (S0, S1) or one arm of a block, for one attempt.
type Record struct {
	SchemaVersion string    `json:"schema_version"`
	RunID         string    `json:"run_id"`
	Phase         string    `json:"phase"`
	Protocol      Protocol  `json:"protocol"`
	BlockID       string    `json:"block_id"`
	Step          string    `json:"step"`
	Attempt       int       `json:"attempt"`
	Parent        *Parent   `json:"parent"`
	Task          Task      `json:"task"`
	Pins          Pins      `json:"pins"`
	StartedAt     time.Time `json:"started_at"`
	EndedAt       time.Time `json:"ended_at"`
	Exit          Exit      `json:"exit"`
	Processes     []Process `json:"processes"`
	Trees         []Tree    `json:"trees"`
	Findings      []Finding `json:"findings"`
	Grades        Grades    `json:"grades"`
}

// Protocol names the frozen protocol, so the analysis can show that it came before the trial.
type Protocol struct {
	ID     string `json:"id"`
	SHA256 string `json:"sha256"`
}

// Parent is the snapshot the step started from. Rerunning a parent discards the records that name its old attempt.
type Parent struct {
	Step           string `json:"step"`
	Attempt        int    `json:"attempt"`
	SnapshotSHA256 string `json:"snapshot_sha256"`
}

// Task identifies the task. Cluster is its generated program or its real repository, the unit standard errors cluster by.
type Task struct {
	ID       string `json:"id"`
	Language string `json:"language"`
	Kind     string `json:"kind"`
	Cluster  string `json:"cluster"`
	SHA256   string `json:"sha256"`
}

// Pins are the versions the trial ran with. The credential's identity is pinned too, but never recorded, because it
// is an account identifier.
type Pins struct {
	Coach            CoachBuild        `json:"coach"`
	HookScriptSHA256 string            `json:"hook_script_sha256"`
	TypeScript       string            `json:"typescript"`
	Solver           Solver            `json:"solver"`
	Isolation        string            `json:"isolation"`
	ImageSHA256      string            `json:"image_sha256"`
	GeneratorVersion string            `json:"generator_version"`
	Prompts          map[string]string `json:"prompts"`
	Detectors        map[string]string `json:"detectors"`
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
	Status Measured[int64] `json:"status"`
}

// Process is one run of the agent CLI within a step.
type Process struct {
	Role         string          `json:"role"`
	StartedAt    time.Time       `json:"started_at"`
	EndedAt      time.Time       `json:"ended_at"`
	Exit         Exit            `json:"exit"`
	Turns        Measured[int64] `json:"turns"`
	Continues    *Continuation   `json:"continues"`
	BuildCache   BuildCache      `json:"build_cache"`
	FirstRequest Tokens          `json:"first_request"`
	Usage        []ModelUsage    `json:"usage"`
	Calls        []Call          `json:"calls"`
	// ExpectedHookRuns is what the arm should have; a different number of hook runs is an integrity failure to report,
	// not a reason to lose the record.
	ExpectedHookRuns int        `json:"expected_hook_runs"`
	CoachRuns        []CoachRun `json:"coach_runs"`
}

// Continuation is the session a process carries on. GapMS is the time from that session's last model call to this
// process's first, which decides whether the prompt cache was still alive.
type Continuation struct {
	Step    string          `json:"step"`
	Attempt int             `json:"attempt"`
	GapMS   Measured[int64] `json:"gap_ms"`
}

// BuildCache is the state of the compiler caches when the process started. Equal hashes show that arms started equal.
type BuildCache struct {
	State  string `json:"state"`
	SHA256 string `json:"sha256,omitempty"`
}

// Tokens counts tokens by kind. CacheWrite1h is the part of CacheWrite with the one-hour lifetime the study pins.
type Tokens struct {
	Input        Measured[int64] `json:"input"`
	CacheWrite   Measured[int64] `json:"cache_write"`
	CacheWrite1h Measured[int64] `json:"cache_write_1h"`
	CacheRead    Measured[int64] `json:"cache_read"`
	Output       Measured[int64] `json:"output"`
}

// ModelUsage is one model's session totals as the CLI reported them, and the part it had before this process. The
// process's own use is the difference, which the analysis computes.
type ModelUsage struct {
	Model      string `json:"model"`
	Cumulative Tokens `json:"cumulative"`
	Inherited  Tokens `json:"inherited"`
}

type Call struct {
	At     time.Time `json:"at"`
	Model  string    `json:"model"`
	Agent  string    `json:"agent"`
	Tokens Tokens    `json:"tokens"`
}

// CoachRun is one run of Coach, started by the hook or by the agent, with the text the agent was shown.
type CoachRun struct {
	Trigger    string          `json:"trigger"`
	StartedAt  time.Time       `json:"started_at"`
	DurationMS Measured[int64] `json:"duration_ms"`
	Status     Measured[int64] `json:"status"`
	Output     string          `json:"output"`
}

// Tree is the change as it stood at one point: after request 1, when a review started, or at the end.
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

// Grades hold no match between findings and problems: matching reads the kept findings and can be repeated.
type Grades struct {
	Problems         []Problem       `json:"problems"`
	RequestCompleted Measured[bool]  `json:"request_completed"`
	NothingBroken    Measured[bool]  `json:"nothing_broken"`
	NewProblems      Measured[int64] `json:"new_problems"`
}

// Problem is one planted problem. Present says, for each recorded tree, whether its proof still found it.
type Problem struct {
	ID      string                    `json:"id"`
	Class   string                    `json:"class"`
	Side    string                    `json:"side"`
	Present map[string]Measured[bool] `json:"present"`
}
