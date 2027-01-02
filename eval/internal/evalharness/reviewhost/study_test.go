package reviewhost_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gbytes"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewhost"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

const (
	studyBranch  = "claude/project-thread-06apl8"
	protocolFile = "eval/protocol/coach-vs-blind-review.json"
	secret       = "invented-token-abcdefgh"
)

// study is the whole surroundings of a runner, all of them stand-ins on this computer: GitHub's API, the study branch,
// the results' remote, the clock and the agents.
type study struct {
	home     string
	branch   repository
	results  repository
	comments []map[string]any
	pulls    []map[string]any
	api      *httptest.Server
	runner   *reviewhost.Runner
	said     *gbytes.Buffer
	draft    map[string]any

	mu       sync.Mutex
	clock    time.Time
	slept    []time.Duration
	started  []string
	cells    []string
	labels   map[string]string
	work     func(ctx context.Context, settings reviewrun.Settings, block reviewrun.Block, limits func(reviewrun.Limits)) error
	onSleep  func(n int)
	parallel int
	most     int
}

// budget is the protocol's, as the study's own draft has it.
func budget() map[string]any {
	return map[string]any{
		"steps": map[string]any{"author": 25, "review": 20, "act": 12, "review_and_act": 32}, "turns_per_run": 50, "tokens_per_run": 5_000_000, "timeout_seconds": 1200,
		"near_stop": 40, "most_at_stated": 0.3,
		"larger": map[string]any{"steps": map[string]any{"author": 38, "review": 30, "act": 18, "review_and_act": 48}, "turns_per_run": 80, "tokens_per_run": 10_000_000, "timeout_seconds": 1800},
	}
}

func newStudy() *study {
	GinkgoHelper()
	s := &study{home: GinkgoT().TempDir(), branch: newRepository(), results: newRepository(), said: gbytes.NewBuffer(), labels: map[string]string{}, clock: noon.Add(-6 * time.Hour)}
	s.results.commit("start", map[string]string{"README.md": "x"})
	s.branch.git("checkout", "--quiet", "-b", studyBranch)
	start := s.branch.commit("start", map[string]string{"README.md": "x"})
	Expect(os.WriteFile(filepath.Join(s.home, "private-terms.txt"), []byte("invented-codename\n"), 0o600)).To(Succeed())
	s.api = httptest.NewServer(http.HandlerFunc(s.github))
	DeferCleanup(s.api.Close)
	s.pulls = []map[string]any{{"number": 77}}

	var tasks []reviewtasks.Task
	trees := map[string]map[string]string{"go": {}, "typescript": {}}
	for _, language := range []string{"go", "typescript"} {
		short := map[string]string{"go": "go", "typescript": "ts"}[language]
		tasks = append(tasks, reviewtasks.Task{ID: short + "-p1", Language: language, Phase: "pilot", Source: "synthetic", InspiredBy: []string{"T1"}, HasProblems: true})
		for i := 1; i <= 3; i++ {
			id := fmt.Sprintf("%s-%02d", short, i)
			trees[language][id] = reviewrecords.SHA256([]byte(id))
			tasks = append(tasks, reviewtasks.Task{
				ID: id, Language: language, Phase: "confirmatory", Source: "synthetic", InspiredBy: []string{"T1"}, HasProblems: i != 3,
			})
		}
	}
	s.draft = map[string]any{
		"schema_version": "1", "status": "draft", "protocol_id": "coach-vs-blind-review", "arms": []any{"none", "blind"},
		"sample": map[string]any{"tasks_per_language": 3, "sources": map[string]any{
			"go":         map[string]any{"synthetic": map[string]any{"tasks": 3, "with_problems": 2}},
			"typescript": map[string]any{"synthetic": map[string]any{"tasks": 3, "with_problems": 2}},
		}},
		"parallel_runs": 1, "pilot": map[string]any{"records_sha256": nil, "tasks_per_language": 1},
		"seeds":  map[string]any{"order": "seed", "tasks_sha256": trees, "keys_sha256": strings.Repeat("b", 64)},
		"budget": budget(), "alpha": 0.05, "clock": map[string]any{"last_start": "2027-01-01T18:00:00Z", "stop_open_runs": "2027-01-01T18:30:00Z"},
	}
	draft, err := reviewhost.ParseProtocol(s.encode(s.draft))
	Expect(err).NotTo(HaveOccurred())
	var permission reviewhost.Permission
	Expect(json.Unmarshal([]byte(permissionRecord(nil)), &permission)).To(Succeed())
	permission.Caps.TokensPerRun, permission.Caps.TimeoutSeconds = 5_000_000, 1200
	hash := strings.Repeat("0", 64)
	s.runner = &reviewhost.Runner{
		Home: reviewhost.Home(s.home), Commit: start, Permission: permission, Draft: draft, Tasks: tasks, Capacity: 4,
		TaskTrees: trees, KeysSHA256: strings.Repeat("b", 64),
		Remotes: reviewhost.Remotes{Study: s.branch.dir, Results: s.results.dir, API: s.api.URL},
		Known:   []string{"invented-hostname"}, Token: reviewrun.NewSecret(secret),
		Versions: reviewrecords.Versions{
			Coach:            reviewrecords.CoachBuild{Version: "v0.18.0", Commit: strings.Repeat("1", 40), BinarySHA256: hash},
			HookScriptSHA256: hash, TypeScript: "7.0.2", Isolation: "stand-in", ImageSHA256: hash, GeneratorVersion: "none",
			Solver:  reviewrecords.Solver{Name: "claude-code", Version: "2.1.358", Model: "claude-opus-5-6", Effort: "high"},
			Prompts: map[string]string{"author": hash},
		},
		LabelPrompt: "LABEL\n{{items}}", Draw: s.draw, Label: s.label,
		RunBlock: s.block, Now: s.now, Sleep: s.sleep, Online: func(context.Context) bool { return true }, Say: s.said,
	}
	s.onSleep = func(n int) {
		if n > 100 {
			Fail("the runner waits for ever")
		}
	}
	return s
}

func (s *study) encode(document map[string]any) []byte {
	GinkgoHelper()
	data, err := json.MarshalIndent(document, "", "  ")
	Expect(err).NotTo(HaveOccurred())
	return data
}

func (s *study) parse() reviewhost.Protocol {
	GinkgoHelper()
	protocol, err := reviewhost.ParseProtocol(s.encode(s.draft))
	Expect(err).NotTo(HaveOccurred())
	return protocol
}

func (s *study) now() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clock = s.clock.Add(time.Second)
	return s.clock
}

func (s *study) sleep(ctx context.Context, d time.Duration) error {
	s.mu.Lock()
	s.clock = s.clock.Add(d)
	s.slept = append(s.slept, d)
	n := len(s.slept)
	s.mu.Unlock()
	s.onSleep(n)
	return ctx.Err()
}

// block stands in for a whole block: it keeps one record for its author session, unless work says otherwise.
func (s *study) block(ctx context.Context, settings reviewrun.Settings, block reviewrun.Block, limits func(reviewrun.Limits), keep func(reviewrecords.Record) error) error {
	s.mu.Lock()
	s.started = append(s.started, fmt.Sprintf("%s/%s.%d", settings.Phase, block.Task.ID, block.Attempt))
	s.parallel++
	s.most = max(s.most, s.parallel)
	s.mu.Unlock()
	defer func() { s.mu.Lock(); s.parallel--; s.mu.Unlock() }()
	if err := keep(authorRecord(settings, block, s.now())); err != nil {
		return err
	}
	if s.work != nil {
		return s.work(ctx, settings, block, limits)
	}
	return nil
}

func authorRecord(settings reviewrun.Settings, block reviewrun.Block, at time.Time) reviewrecords.Record {
	hash := strings.Repeat("0", 64)
	number := reviewrecords.Known[int64]
	none := reviewrecords.Tokens{UncachedInput: number(0), CacheWrite: number(0), CacheWrite1h: number(0), CacheRead: number(0), Output: number(0)}
	used := reviewrecords.Tokens{UncachedInput: number(100), CacheWrite: number(200), CacheWrite1h: number(0), CacheRead: number(3000), Output: number(50)}
	hooks := 0
	exit := reviewrecords.Exit{Reason: "completed", Code: number(0)}
	return reviewrecords.Record{
		SchemaVersion: "1", RunID: settings.RunID, Phase: settings.Phase, Protocol: settings.Protocol, BlockID: block.Task.ID,
		Step: "author", Repeat: 1, Attempt: block.Attempt, Versions: settings.Versions, StartedAt: at, EndedAt: at, Exit: exit,
		Task:     reviewrecords.Task{ID: block.Task.ID, Language: block.Task.Language, Origin: block.Task.Source, Source: "T1", SHA256: hash},
		Trees:    []reviewrecords.Tree{{At: "end", SHA256: hash, Diff: ""}},
		Findings: reviewrecords.Unknown[[]reviewrecords.Finding]("no_review_in_this_step"),
		Processes: []reviewrecords.Process{{
			Role: "author", StartedAt: at, EndedAt: at, Exit: exit, Turns: number(1), Calls: []reviewrecords.Call{},
			CoachRuns: []reviewrecords.CoachRun{}, ExpectedHookRuns: &hooks,
			Usage: []reviewrecords.ModelUsage{{Model: "claude-opus-5-6", SessionTotal: used, BeforeProcess: none}},
		}},
	}
}

func (s *study) github(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch r.URL.Path {
	case "/repos/lousy-agents/coach/pulls":
		Expect(r.URL.Query().Get("head")).To(Equal("lousy-agents:" + studyBranch))
		_ = json.NewEncoder(w).Encode(s.pulls)
	case "/repos/lousy-agents/coach/issues/77/comments":
		_ = json.NewEncoder(w).Encode(s.comments)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// published reads a file of the results branch as it is on the remote.
func (s *study) published(name string) string {
	GinkgoHelper()
	return s.results.git("show", "review-study-results:eval/review-study/records/"+name)
}

func (s *study) publishedFiles() []string {
	GinkgoHelper()
	return strings.Split(s.results.git("ls-tree", "-r", "--name-only", "review-study-results"), "\n")
}

// freeze commits a protocol made from the draft to the study branch, and posts its hash on the final pull request.
func (s *study) freeze(change func(map[string]any)) (sha, commit string) {
	GinkgoHelper()
	var document map[string]any
	Expect(json.Unmarshal(s.encode(s.draft), &document)).To(Succeed())
	document["status"] = "frozen"
	document["pilot"].(map[string]any)["records_sha256"] = s.pilotHash()
	if change != nil {
		change(document)
	}
	data := s.encode(document)
	sha = reviewrecords.SHA256(data)
	commit = s.branch.commit("freeze", map[string]string{protocolFile: string(data)})
	s.comment("OWNER", "Protocol frozen: "+sha+" at "+commit)
	return sha, commit
}

func (s *study) comment(association, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.comments = append(s.comments, map[string]any{"body": body, "author_association": association})
}

func (s *study) pilotHash() string {
	GinkgoHelper()
	var listing struct {
		RecordsSHA256 string `json:"records_sha256"`
	}
	Expect(json.Unmarshal([]byte(s.published("pilot-blocks.json")), &listing)).To(Succeed())
	return listing.RecordsSHA256
}

// freezeOnce freezes the protocol the first time the runner waits.
func (s *study) freezeOnce(change func(map[string]any)) {
	s.onSleep = func(n int) {
		if n == 1 {
			s.freeze(change)
		}
		if n > 50 {
			Fail("the runner waits for ever")
		}
	}
}

// seededOrder is the order that the protocol's seed gives: each language in its own, with the task without problems
// last, and Go and TypeScript in turn.
func seededOrder() []string {
	golang := append(reviewrun.BlockOrder([]string{"go-01", "go-02"}, "seed"), "go-03")
	typescript := append(reviewrun.BlockOrder([]string{"ts-01", "ts-02"}, "seed"), "ts-03")
	var order []string
	for i := range golang {
		order = append(order, golang[i], typescript[i])
	}
	return order
}

func (s *study) confirmatory() []string {
	return slices.DeleteFunc(slices.Clone(s.started), func(name string) bool { return !strings.HasPrefix(name, "confirmatory/") })
}

// draw stands in for the drawing of findings: one batch per two records.
func (s *study) draw(_ context.Context, records []reviewrecords.Record, _ []reviewtasks.Task, seed string) (reviewhost.Sample, error) {
	var names []string
	for _, record := range records {
		names = append(names, record.Name())
	}
	slices.Sort(names)
	sample := reviewhost.Sample{Key: json.RawMessage(`{"seed":"` + seed + `","records":` + fmt.Sprint(len(names)) + `}`)}
	for batch := range slices.Chunk(names, 2) {
		sample.Items = append(sample.Items, batch)
	}
	return sample, nil
}

func (s *study) label(_ context.Context, _ reviewrun.Settings, prompt string, _ func(reviewrun.Limits)) (reviewrun.Answer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	number := fmt.Sprint(len(s.labels) + 1)
	s.labels[number] = prompt
	s.started = append(s.started, "label/"+number)
	at := s.clock
	return reviewrun.Answer{
		Text: `{"finding": "f01", "problem": null}`, StartedAt: at, EndedAt: at,
		Exit: reviewrecords.Exit{Reason: "completed", Code: reviewrecords.Known[int64](0)}, Tokens: 100,
	}, nil
}
