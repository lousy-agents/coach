package reviewhost

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewsandbox"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

const (
	tasksDir        = "eval/fixtures/review"
	hookScriptPath  = "eval/internal/evalgen/coach-self-review.sh"
	labelPromptName = "label-findings"
	homeVariable    = "COACH_REVIEW_HOME"
	anthropic       = "https://api.anthropic.com/"
)

// study is what the real host needs in several places: the tasks and prompts of the checkout, and the images.
type study struct {
	plan    Study
	home    Home
	prompts reviewrun.Prompts
	// labelPrompt is what the two labelling agents are asked. The runs do not use it, so their records do not name it.
	labelPrompt string
	recipe      reviewsandbox.Recipe
	images      reviewsandbox.Images
	log         io.Writer
	// standIn answers in the model's place in the tests. The commands never set it.
	standIn *reviewsandbox.StandIn
}

// NewHost makes the host for a checkout of the study branch.
func NewHost(checkout string, plan Study, out io.Writer) (*Host, error) {
	s, err := openStudy(checkout, plan)
	if err != nil {
		return nil, err
	}
	h := &Host{
		Study: plan, Checkout: checkout, Home: s.home, Out: out, Now: time.Now, Getenv: os.Getenv,
		Remotes: func(ctx context.Context) (Remotes, error) { return GitHubRemotes(ctx, checkout) },
		Pins:    func(ctx context.Context) (Pins, error) { return s.pins(ctx) },
		Docker: func(ctx context.Context) (Docker, error) {
			server, err := s.recipe.Docker.Server(ctx)
			return Docker(server), err
		},
		Images:      s.findOrBuild,
		Network:     func(ctx context.Context) error { return reviewsandbox.CheckNetwork(ctx, s.recipe.Docker, s.images) },
		FreeDiskGiB: func(ctx context.Context) (int, error) { return s.freeDisk(ctx) },
		StaysAwake:  staysAwake,
		ClockSkew:   clockSkew,
	}
	h.Rehearse = func(ctx context.Context, draft Protocol) (string, error) {
		_, _ = fmt.Fprintln(out, "      Full task       running one task in each language with a stand-in for the model, one to three minutes")
		return s.rehearse(ctx, draft, knownValues(ctx, checkout))
	}
	h.Begin = func(ctx context.Context, ready Ready) error { return s.begin(ctx, h, ready) }
	s.log = out
	return h, nil
}

func openStudy(checkout string, plan Study) (*study, error) {
	home := os.Getenv(homeVariable)
	if home == "" {
		user, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		home = filepath.Join(user, "coach-review-study")
	}
	if err := os.MkdirAll(home, 0o700); err != nil {
		return nil, err
	}
	prompts, err := reviewrun.LoadPrompts(filepath.Join(checkout, filepath.FromSlash(plan.Prompts)))
	if err != nil {
		return nil, err
	}
	labelPrompt, err := os.ReadFile(filepath.Join(checkout, filepath.FromSlash(FirstStudy.Prompts), labelPromptName+".md"))
	if err != nil {
		return nil, err
	}
	tasks, err := reviewtasks.LoadAll(filepath.Join(checkout, filepath.FromSlash(tasksDir)))
	if err != nil {
		return nil, err
	}
	if len(pilotTasks(tasks)) == 0 || len(pilotTasks(tasks)) == len(tasks) {
		return nil, fmt.Errorf("%s has no pilot tasks or no others", tasksDir)
	}
	return &study{plan: plan, home: Home(home), prompts: prompts, labelPrompt: string(labelPrompt), recipe: reviewsandbox.Recipe{
		Tasks: tasks, HookScript: filepath.Join(checkout, filepath.FromSlash(hookScriptPath)), Cache: Home(home).CacheDir(),
	}}, nil
}

func (s *study) pins(ctx context.Context) (Pins, error) {
	pins, err := CurrentPins(ctx, s.recipe, s.prompts)
	if err == nil && s.plan.Name == FirstStudy.Name {
		pins.Prompts[labelPromptName] = reviewrecords.SHA256([]byte(s.labelPrompt))
	}
	return pins, err
}

func (s *study) findOrBuild(ctx context.Context) error {
	images, err := s.recipe.Find(ctx)
	if errors.Is(err, reviewsandbox.ErrNoImages) {
		_, _ = fmt.Fprintln(s.log, "      Images          building them, which takes some minutes the first time")
		images, err = s.build(ctx)
	}
	s.images = images
	return err
}

func (s *study) build(ctx context.Context) (reviewsandbox.Images, error) {
	path := s.home.path("state", "build.log")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return reviewsandbox.Images{}, err
	}
	log, err := os.Create(path)
	if err != nil {
		return reviewsandbox.Images{}, err
	}
	defer func() { _ = log.Close() }()
	images, err := s.recipe.Build(ctx, log)
	if err != nil {
		err = fmt.Errorf("%w. Docker's own messages are in %s", err, path)
	}
	return images, err
}

func (s *study) freeDisk(ctx context.Context) (int, error) {
	var disk syscall.Statfs_t
	if err := syscall.Statfs(string(s.home), &disk); err != nil {
		return 0, err
	}
	free := int(disk.Bavail * uint64(disk.Bsize) >> 30)
	// Docker on a Mac has a disk of its own, which only a container can see. Without an image there is nothing to ask.
	if images, err := s.recipe.Find(ctx); err == nil {
		if inDocker, err := s.recipe.Docker.FreeDiskGiB(ctx, images.Agent.Tag); err == nil {
			free = min(free, inDocker)
		}
	}
	return free, nil
}

// knownValues name this computer or its owner, and may be in no published file. Short or general ones are left out,
// because they would hold back records that say nothing private.
func knownValues(ctx context.Context, checkout string) []string {
	var values []string
	add := func(value string, err error) {
		value = strings.TrimSpace(value)
		if err == nil && len(value) >= 5 && !slices.Contains([]string{"agent", "admin", "developer", "localhost", "/root"}, strings.ToLower(value)) {
			values = append(values, value)
		}
	}
	add(gitOutput(ctx, checkout, "config", "user.email"))
	if name, err := gitOutput(ctx, checkout, "config", "user.name"); strings.Contains(strings.TrimSpace(name), " ") {
		add(name, err)
	}
	add(os.Hostname())
	add(os.UserHomeDir())
	if account, err := user.Current(); err == nil {
		add(account.Username, nil)
	}
	return values
}

// begin runs the study. The computer stays awake and the terminal's end does not end it.
func (s *study) begin(ctx context.Context, h *Host, ready Ready) error {
	log, err := os.OpenFile(s.home.path("state", "run.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if errors.Is(err, os.ErrNotExist) {
		if err = os.MkdirAll(s.home.path("state"), 0o700); err == nil {
			log, err = os.OpenFile(s.home.path("state", "run.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		}
	}
	if err != nil {
		return err
	}
	defer func() { _ = log.Close() }()
	awake, err := keepAwake(os.Getpid())
	if err != nil {
		return err
	}
	defer awake()
	runner := &Runner{
		Study: s.plan, TreesWithoutRules: ready.Pins.TasksWithoutRules,
		Home: s.home, Commit: ready.Commit, Permission: ready.Permission, Draft: ready.Draft, Tasks: s.recipe.Tasks,
		TaskTrees: ready.Pins.Tasks, KeysSHA256: ready.Pins.Keys, Unchanged: s.unchanged(), Prompts: s.prompts,
		Versions: versions(ready.Draft, ready.Permission, s.images, s.prompts), Token: ready.Token,
		Known: knownValues(ctx, h.Checkout), Remotes: ready.Remotes, Capacity: ready.Capacity, Locked: ready.Locked,
		LabelPrompt: s.labelPrompt, Draw: drawFindings,
		RunBlock: s.runBlock, Label: s.label,
		Now: time.Now, Sleep: sleepByTheClock, Tidy: s.recipe.Docker.Sweep, Online: s.online, Say: io.MultiWriter(log, forgiving{h.Out}),
	}
	return runner.Start(ctx)
}

func (s *study) runBlock(ctx context.Context, settings reviewrun.Settings, block reviewrun.Block, limits func(reviewrun.Limits), keep func(reviewrecords.Record) error) error {
	return s.inSandbox(ctx, func(sandbox reviewrun.Sandbox) error {
		return reviewrun.Run(ctx, settings, sandbox, block, limits, keep)
	})
}

func (s *study) label(ctx context.Context, settings reviewrun.Settings, prompt string, limits func(reviewrun.Limits)) (answer reviewrun.Answer, err error) {
	err = s.inSandbox(ctx, func(sandbox reviewrun.Sandbox) error {
		answer, err = reviewrun.Label(ctx, settings, sandbox, prompt, limits)
		return err
	})
	return answer, err
}

// inSandbox gives each block a gateway of its own, so that one that fails takes no other block with it.
func (s *study) inSandbox(ctx context.Context, run func(reviewrun.Sandbox) error) error {
	sandbox, err := reviewsandbox.Start(ctx, s.recipe.Docker, s.images, s.standIn)
	if err != nil {
		return err
	}
	// A gateway that cannot be removed costs nothing, and the next start sweeps it up.
	defer func() { _ = sandbox.Close() }()
	return run(sandbox)
}

// unchanged says whether the files of the tasks are still what they were when this was called.
func (s *study) unchanged() func() bool {
	before, beforeErr := reviewtasks.HashSet(s.recipe.Tasks)
	return func() bool {
		now, err := reviewtasks.HashSet(s.recipe.Tasks)
		return err == nil && beforeErr == nil && now == before
	}
}

// online asks for any answer at all from Anthropic's API, without a login and so without a model call.
func (s *study) online(ctx context.Context) bool {
	docker := s.recipe.Docker
	docker.Limit = 30 * time.Second
	if _, err := docker.Server(ctx); err != nil {
		return false
	}
	return answers(ctx, anthropic)
}

func answers(ctx context.Context, address string) bool {
	request, err := http.NewRequestWithContext(ctx, http.MethodHead, address, nil)
	if err != nil {
		return false
	}
	response, err := apiClient.Do(request)
	if err != nil {
		return false
	}
	_ = response.Body.Close()
	return response.StatusCode < http.StatusInternalServerError
}

// sleepByTheClock goes by the time of day, because a timer stands still while the computer sleeps.
func sleepByTheClock(ctx context.Context, d time.Duration) error {
	end := time.Now().Round(0).Add(d)
	for {
		left := time.Until(end)
		if left <= 0 {
			return ctx.Err()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(min(left, 30*time.Second)):
		}
	}
}

// forgiving drops what cannot be written, because the terminal may be closed long before the study ends.
type forgiving struct{ io.Writer }

func (f forgiving) Write(data []byte) (int, error) {
	_, _ = f.Writer.Write(data)
	return len(data), nil
}

func clockSkew(ctx context.Context) (time.Duration, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodHead, anthropic, nil)
	if err != nil {
		return 0, err
	}
	response, err := apiClient.Do(request)
	if err != nil {
		return 0, err
	}
	_ = response.Body.Close()
	date := response.Header.Get("Date")
	theirs, err := http.ParseTime(date)
	if err != nil {
		return 0, fmt.Errorf("Anthropic's answer does not say what time it is: %q", date)
	}
	return time.Since(theirs), nil
}

// staysAwake finds what would put the computer to sleep and cannot be held off.
func staysAwake(ctx context.Context) error {
	if runtime.GOOS != "darwin" {
		if _, err := exec.LookPath("systemd-inhibit"); err != nil {
			return errors.New("systemd-inhibit is not there, so this program cannot hold off sleep")
		}
		if out, err := exec.CommandContext(ctx, "systemd-inhibit", "--what=idle:sleep", "true").CombinedOutput(); err != nil {
			return fmt.Errorf("systemd-inhibit cannot hold off sleep: %s", strings.TrimSpace(string(out)))
		}
		return nil
	}
	power, err := exec.CommandContext(ctx, "pmset", "-g", "batt").Output()
	if err != nil {
		return err
	}
	if !strings.Contains(string(power), "AC Power") {
		return errors.New("this Mac runs on its battery. Plug it in, and keep its lid open: a closed lid puts it to sleep")
	}
	return nil
}

// keepAwake holds off sleep until the returned function is called or the process ends.
func keepAwake(pid int) (func(), error) {
	command := exec.Command("caffeinate", "-ims", "-w", fmt.Sprint(pid))
	if runtime.GOOS != "darwin" {
		command = exec.Command("systemd-inhibit", "--what=idle:sleep", "--why=The review study runs", "tail", "--pid", fmt.Sprint(pid), "--follow", "/dev/null")
	}
	// A group of its own keeps the terminal's signals from it.
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := command.Start(); err != nil {
		return nil, err
	}
	return func() { _ = command.Process.Kill(); _ = command.Wait() }, nil
}

// PrintPins writes what the protocol has to state, and the order of the blocks. It needs neither Docker nor a login.
func PrintPins(ctx context.Context, checkout string, plan Study, out io.Writer) error {
	s, err := openStudy(checkout, plan)
	if err != nil {
		return err
	}
	pins, err := s.pins(ctx)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(checkout, filepath.FromSlash(plan.Draft)))
	if err != nil {
		return err
	}
	draft, err := ParseProtocol(data)
	if err != nil {
		return err
	}
	order := draft.seededOrder(s.recipe.Tasks)
	if draft.hasCells() {
		_, order = draft.units(phasePilot, nil, s.recipe.Tasks)
	}
	document := struct {
		Pins  json.RawMessage `json:"pins"`
		Seeds map[string]any  `json:"seeds"`
		Order []string        `json:"order_of_blocks"`
	}{Order: order, Seeds: map[string]any{"order": draft.Seeds.Order, "tasks_sha256": pins.Tasks, "tasks_without_rules_sha256": pins.TasksWithoutRules, "keys_sha256": pins.Keys}}
	if document.Pins, err = json.Marshal(map[string]any{
		"coach":              map[string]any{"version": pins.CoachVersion, "commit": pins.CoachCommit, "binary_sha256": pins.CoachBinary},
		"hook_script_sha256": pins.HookScript, "typescript": pins.TypeScript, "cli_version": pins.CLIVersion,
		"images": pins.Images, "prompts_sha256": pins.Prompts,
	}); err != nil {
		return err
	}
	text, err := encodeJSON(document)
	if err == nil {
		_, err = out.Write(text)
	}
	return err
}
