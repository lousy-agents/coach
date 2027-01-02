package reviewhost

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

// Docker is what the check reads about the Docker server.
type Docker struct {
	Version    string
	Processors int
	MemoryMiB  int64
}

// Host is the owner's computer. The functions look at what a test cannot have; NewHost gives the real ones.
type Host struct {
	// Study is the first one when it is not set.
	Study    Study
	Checkout string
	Home     Home
	Out      io.Writer
	Now      func() time.Time
	Getenv   func(string) string

	Remotes func(ctx context.Context) (Remotes, error)
	Pins    func(ctx context.Context) (Pins, error)
	Docker  func(ctx context.Context) (Docker, error)
	// Images finds the images or builds them.
	Images func(ctx context.Context) error
	// Network proves that an agent's container reaches Anthropic and nothing else.
	Network func(ctx context.Context) error
	// Rehearse runs the pilot tasks through every arm with a scripted stand-in for the model.
	Rehearse    func(ctx context.Context, draft Protocol) (string, error)
	StaysAwake  func(ctx context.Context) error
	FreeDiskGiB func(ctx context.Context) (int, error)
	ClockSkew   func(ctx context.Context) (time.Duration, error)
	// Begin runs the study.
	Begin func(ctx context.Context, ready Ready) error
}

// Ready is what a passed check found, and all that a run starts from.
type Ready struct {
	fresh      bool
	Commit     string
	Permission Permission
	Draft      Protocol
	Pins       Pins
	Token      reviewrun.Secret
	Remotes    Remotes
	Capacity   int
	// Locked means that the start command already keeps other runners out.
	Locked bool
}

const (
	leastDockerMajor    = 28
	processorsPerBlock  = 2
	memoryPerBlockMiB   = 3200
	leastFreeDiskGiB    = 20
	mostClockSkew       = 2 * time.Minute
	tokenPrefix         = "sk-ant-"
	apiKeyPrefix        = "sk-ant-api"
	tokenAdvice         = "Run `claude setup-token` and save the token, alone on one line, as %s"
	checkNameColumnSize = 15
)

type check struct {
	name string
	run  func(ctx context.Context, ready *Ready) (string, error)
	// after names the checks without which this one means nothing.
	after []string
}

func (h *Host) checks() []check {
	containers := []string{"Private words", "Protocol draft", "Disk", "Docker"}
	return []check{
		{name: "Permission", run: h.permission},
		{name: "No API key", run: func(context.Context, *Ready) (string, error) { return "none is set", CheckNoAPIKey(h.Getenv) }},
		{name: "Login token", run: h.token},
		{name: "Private words", run: h.privateWords},
		{name: "Checkout", run: h.checkout},
		{name: "Study branch", run: h.studyBranch},
		{name: "Results branch", run: h.resultsBranch},
		{name: "Pull request", after: []string{"Study branch"}, run: h.pullRequest},
		{name: "Protocol draft", run: h.draft},
		{name: "Clock", run: h.clock},
		{name: "Stays awake", run: func(ctx context.Context, _ *Ready) (string, error) {
			return "sleep is held off while the study runs", h.StaysAwake(ctx)
		}},
		{name: "Disk", run: h.disk},
		{name: "Docker", run: h.docker},
		{name: "Images", after: containers, run: func(ctx context.Context, _ *Ready) (string, error) { return "both are here", h.Images(ctx) }},
		{name: "Network", after: append([]string{"Images"}, containers...), run: func(ctx context.Context, _ *Ready) (string, error) {
			return "a container reaches api.anthropic.com and nothing else", h.Network(ctx)
		}},
		{name: "Full task", after: append([]string{"Images"}, containers...), run: func(ctx context.Context, ready *Ready) (string, error) { return h.Rehearse(ctx, ready.Draft) }},
	}
}

// Check prints one line for each thing the study needs, and says whether all of it is there. It calls no model.
func (h *Host) Check(ctx context.Context) (Ready, bool) { return h.check(ctx, false) }

// check with fresh is for a new run, which takes nothing over from the one that is there.
func (h *Host) check(ctx context.Context, fresh bool) (Ready, bool) {
	ready := Ready{fresh: fresh || h.otherStudysRun()}
	checks, failed := h.checks(), map[string]bool{}
	for _, each := range checks {
		if first := slices.IndexFunc(each.after, func(name string) bool { return failed[name] }); first >= 0 {
			h.line("skip", each.name, fmt.Sprintf("checked once %q is repaired", each.after[first]))
			continue
		}
		detail, err := each.run(ctx, &ready)
		if err != nil {
			failed[each.name] = true
			h.line("FAIL", each.name, err.Error())
			continue
		}
		h.line("ok", each.name, detail)
	}
	if len(failed) > 0 {
		_, _ = fmt.Fprintf(h.Out, "\nResult: %d of %d checks failed. Nothing was started. Repair the lines marked FAIL and run the same command again.\n", len(failed), len(checks))
		return Ready{}, false
	}
	_, _ = fmt.Fprintf(h.Out, "\nResult: ready. Start with: %s\n", h.study().Start)
	return ready, true
}

func (h *Host) line(mark, name, text string) {
	_, _ = fmt.Fprintf(h.Out, "%-4s  %-*s %s\n", mark, checkNameColumnSize, name, text)
}

func (h *Host) permission(ctx context.Context, ready *Ready) (string, error) {
	permission, err := LoadPermission(ctx, h.Checkout, h.Now())
	if err != nil {
		return "", err
	}
	ready.Permission = permission
	return fmt.Sprintf("decision 15.15 allows %d runs until %s", permission.Caps.Trials, permission.Expires), nil
}

func (h *Host) token(_ context.Context, ready *Ready) (string, error) {
	path := h.Home.TokenFile()
	advice := fmt.Sprintf(tokenAdvice, path)
	info, err := os.Stat(path)
	if err != nil {
		return "", errors.New("the token file is not there. " + advice)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return "", fmt.Errorf("others on this computer can read the token file. Run: chmod 600 %s", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", errors.New("the token file cannot be read. " + advice)
	}
	token := strings.TrimSpace(string(data))
	switch {
	case token == "":
		return "", errors.New("the token file is empty. " + advice)
	case strings.ContainsAny(token, " \t\r\n"):
		return "", errors.New("the token file holds more than one line or word. " + advice)
	case !strings.HasPrefix(token, tokenPrefix) || strings.HasPrefix(token, apiKeyPrefix):
		return "", errors.New("the token file does not hold a login token. " + advice)
	}
	ready.Token = reviewrun.NewSecret(token)
	return "the file is there, private and not empty. Only the first pilot run shows whether the login works", nil
}

func (h *Host) privateWords(context.Context, *Ready) (string, error) {
	store := (&session{Runner: &Runner{Home: h.Home, Token: reviewrun.NewSecret(tokenPrefix)}}).store(phasePilot)
	if _, err := store.Scan([]byte("{}")); err != nil {
		return "", fmt.Errorf("%w. Save the words that may never be published, one on each line, as %s", err, h.Home.TermsFile())
	}
	return "the list is there", nil
}

func (h *Host) checkout(ctx context.Context, ready *Ready) (string, error) {
	changed, err := gitOutput(ctx, h.Checkout, "status", "--porcelain")
	if err != nil {
		return "", err
	}
	if changed != "" {
		return "", errors.New("the checkout has files that are not committed. See them with: git status")
	}
	commit, err := gitOutput(ctx, h.Checkout, "rev-parse", "HEAD")
	ready.Commit = strings.TrimSpace(commit)
	return fmt.Sprintf("clean, at %.12s", ready.Commit), err
}

func (h *Host) studyBranch(ctx context.Context, ready *Ready) (string, error) {
	remotes, err := h.Remotes(ctx)
	if err != nil {
		return "", err
	}
	ready.Remotes = remotes
	if err := FetchStudy(ctx, h.Home, remotes, h.study()); err != nil {
		return "", err
	}
	commit, err := gitOutput(ctx, h.Checkout, "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	if _, err := gitOutput(ctx, h.Home.studyClone(), "merge-base", "--is-ancestor", strings.TrimSpace(commit), studyRef); err != nil {
		return "", fmt.Errorf("this checkout's commit is not on the study branch %s. Push it there, or pull that branch", h.study().Branch)
	}
	return "can be fetched, and has this commit", nil
}

func (h *Host) resultsBranch(ctx context.Context, _ *Ready) (string, error) {
	remotes, err := h.Remotes(ctx)
	if err != nil {
		return "", err
	}
	if err := tryPush(ctx, h.Home.path("push-check"), remotes.Results, h.study().Results); err != nil {
		return "", fmt.Errorf("this computer's Git login cannot push to %s without asking: %w", h.study().Results, err)
	}
	return "this computer's Git login can push to it", nil
}

// pullRequest finds where the frozen protocol will be announced. Without it the confirmatory runs could never start.
func (h *Host) pullRequest(ctx context.Context, ready *Ready) (string, error) {
	if run, _, err := readState(h.Home.stateFile()); err == nil && run.Frozen != nil && !ready.fresh {
		return "the frozen protocol has been accepted already", nil
	}
	if _, err := announcements(ctx, ready.Remotes.API, h.study()); err != nil {
		return "", err
	}
	return "the final one is open, and its comments can be read", nil
}

// otherStudysRun says whether the run on this computer is one of another study. A new run then puts it aside, as with
// --fresh. A state that cannot be read is left to the checks that need it.
func (h *Host) otherStudysRun() bool {
	run, found, err := readState(h.Home.stateFile())
	return err == nil && found && h.study().ofOther(run)
}

// usedBefore is what other runs have used of the permission. With fresh, the run that is there becomes one of them.
func (h *Host) usedBefore(permission Permission, fresh bool) (spent, error) {
	earlier, err := h.Home.earlierRuns(permission)
	if err != nil {
		return spent{}, err
	}
	var used spent
	used.trials, used.tokens = earlier.spent()
	if run, _, err := readState(h.Home.stateFile()); err != nil {
		return spent{}, err
	} else if fresh && run.Permission.sameGrant(permission) {
		trials, tokens := run.spent()
		used.trials, used.tokens = used.trials+trials, used.tokens+tokens
	}
	return used, nil
}

// startable says why a run by this draft could not do what the draft promises. A run that is there already may end its
// labelling after the last start.
func (h *Host) startable(ready *Ready, draft Protocol) error {
	_, going, err := readState(h.Home.stateFile())
	if err != nil {
		return err
	}
	if (ready.fresh || !going) && !h.Now().Before(draft.Clock.LastStart) {
		return fmt.Errorf("clock.last_start in the draft, %s, has passed. This is for the study's maintainers, not for you", draft.Clock.LastStart.Format(time.RFC3339))
	}
	if !ready.Permission.given() {
		return nil
	}
	return errors.Join(ready.Permission.permits(draft), ready.Permission.covers(draft.Budget))
}

func (h *Host) draft(ctx context.Context, ready *Ready) (string, error) {
	data, err := os.ReadFile(filepath.Join(h.Checkout, filepath.FromSlash(h.study().Draft)))
	if err != nil {
		return "", err
	}
	draft, err := ParseProtocol(data)
	if err != nil {
		return "", err
	}
	pins, err := h.Pins(ctx)
	if err != nil {
		return "", err
	}
	if wrong := pins.mismatches(draft, ready.Permission); len(wrong) > 0 {
		return "", fmt.Errorf("the draft does not state what this runner uses: %s. This is for the study's maintainers, not for you", strings.Join(wrong, ", "))
	}
	if err := h.startable(ready, draft); err != nil {
		return "", err
	}
	used, err := h.usedBefore(ready.Permission, ready.fresh)
	if err != nil {
		return "", err
	}
	if err := ready.Permission.holds(draft, pins.Tasks, used); err != nil {
		return "", err
	}
	ready.Draft, ready.Pins = draft, pins
	return "it states what this runner uses", nil
}

func (h *Host) clock(ctx context.Context, _ *Ready) (string, error) {
	skew, err := h.ClockSkew(ctx)
	if err != nil {
		return "", err
	}
	if skew.Abs() > mostClockSkew {
		return "", fmt.Errorf("this computer's clock is off by %s. Let the system set it", skew.Abs().Round(time.Second))
	}
	return "agrees with Anthropic's", nil
}

func (h *Host) disk(ctx context.Context, _ *Ready) (string, error) {
	free, err := h.FreeDiskGiB(ctx)
	if err != nil {
		return "", err
	}
	if free < leastFreeDiskGiB {
		return "", fmt.Errorf("%d GiB are free, and the study needs %d", free, leastFreeDiskGiB)
	}
	return fmt.Sprintf("%d GiB are free", free), nil
}

func (h *Host) docker(ctx context.Context, ready *Ready) (string, error) {
	docker, err := h.Docker(ctx)
	if err != nil {
		return "", fmt.Errorf("Docker does not answer. Start it: %w", err)
	}
	major, _, _ := strings.Cut(docker.Version, ".")
	if number, err := strconv.Atoi(major); err != nil || number < leastDockerMajor {
		return "", fmt.Errorf("Docker is version %s, and the study needs %d or later", docker.Version, leastDockerMajor)
	}
	width := max(1, ready.Draft.ParallelRuns)
	ready.Capacity = int(min(int64(docker.Processors/processorsPerBlock), docker.MemoryMiB/memoryPerBlockMiB))
	if ready.Capacity < width {
		return "", fmt.Errorf("Docker has %d processors and %d MiB of memory. The study needs %d processors and %d MiB. On a Mac or Windows, set them in Docker Desktop under Settings, Resources",
			docker.Processors, docker.MemoryMiB, width*processorsPerBlock, width*memoryPerBlockMiB)
	}
	return fmt.Sprintf("version %s, with room for %d tasks side by side", docker.Version, ready.Capacity), nil
}

// Start checks the computer again and runs the study. It returns the command's exit code: 0 when the study is done, 1
// when it stopped before its end, and 2 when a check failed and nothing started.
func (h *Host) Start(ctx context.Context, fresh bool) int {
	release, err := h.Home.Lock()
	if err != nil {
		_, _ = fmt.Fprintf(h.Out, "%v. Nothing was started\n", err)
		return 2
	}
	defer release()
	ready, ok := h.check(ctx, fresh)
	if !ok {
		return 2
	}
	ready.Locked = true
	if ready.fresh {
		if err := h.Home.putAside(h.Now()); err != nil {
			_, _ = fmt.Fprintf(h.Out, "The earlier run could not be put aside: %v\n", err)
			return 2
		}
		_, _ = fmt.Fprintln(h.Out, "A run that was on this computer is now in the folder earlier. Nothing of it was deleted.")
	}
	if err := h.Begin(ctx, ready); err != nil {
		_, _ = fmt.Fprintf(h.Out, "\nThe study stopped before its end: %v\n", err)
		var end *stopped
		if !errors.As(err, &end) || end.code != pilotUnfinished {
			_, _ = fmt.Fprintln(h.Out, "To go on from the last finished task, run the same command again.")
		}
		return 1
	}
	return 0
}
