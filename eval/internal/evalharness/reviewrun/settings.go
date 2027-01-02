package reviewrun

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// Settings are what every process of a run has in common.
type Settings struct {
	RunID    string
	Phase    string
	Protocol reviewrecords.Protocol
	Versions reviewrecords.Versions
	Arms     []string
	Seed     string
	Marker   string
	Prompts  Prompts
	Caps     Caps
	// Steps is the budget that each role is told, in model turns. Nothing stops an agent that goes over it.
	Steps map[string]int
	Token Secret
	Now   func() time.Time
}

// As are the same settings for another model and effort, or unchanged without a model.
func (s Settings) As(model, effort string) Settings {
	if model != "" {
		s.Versions.Solver.Model, s.Versions.Solver.Effort = model, effort
	}
	return s
}

// Roles are what an agent process can be. Each is told its own budget.
var Roles = []string{"author", "review", "act", "review_and_act"}

// Caps stop one agent process. A process that reaches one has failed on its own account.
type Caps struct {
	Tokens  int64
	Turns   int
	Timeout time.Duration
}

// Secret is a credential. It prints as a placeholder, so that no message or record can show it by accident.
type Secret struct{ value string }

func NewSecret(value string) Secret { return Secret{value: value} }

func (Secret) String() string   { return "[secret]" }
func (Secret) GoString() string { return "[secret]" }

// Reveal returns the credential. Only the agent's standard input and the privacy scan may have it.
func (s Secret) Reveal() string { return s.value }

// commandLine is how every arm starts the agent. Only the hook's settings and the session differ. There are no
// subagents and no background tasks: the event stream does not show a subagent's final token counts, and a background
// task ends the turn, and so runs the hook, more than once.
func commandLine(settings Settings, kind Kind, resume string) []string {
	args := []string{
		"agent-run", "--print", "--output-format", "stream-json", "--verbose",
		"--include-partial-messages", "--include-hook-events",
		"--model", settings.Versions.Solver.Model, "--effort", settings.Versions.Solver.Effort,
		"--max-turns", itoa(settings.Caps.Turns),
		"--permission-mode", "bypassPermissions", "--setting-sources", "project", "--strict-mcp-config",
		"--disable-slash-commands", "--tools", "Bash,Edit,Glob,Grep,Read,Write",
		// Coach looks at uncommitted changes only, and a blind reviewer gets the whole change however it is stored. So a
		// commit, which the prompts forbid, would count against Coach alone. The last two rules are for "git -C . commit".
		"--disallowedTools", "Bash(git commit:*),Bash(git * commit),Bash(git * commit *)",
	}
	if kind == WithHook {
		args = append(args, "--settings", hookSettingsFile)
	}
	if resume != "" {
		args = append(args, "--resume", resume, "--fork-session")
	}
	return args
}

const hookSettingsFile = "/opt/coach-hook/settings.json"

// inUTC gives the settings a clock in UTC, which the records' schema requires, whatever the computer's zone is.
func (s Settings) inUTC() Settings {
	now := s.Now
	s.Now = func() time.Time { return now().UTC() }
	return s
}

func (s Settings) check(noRules bool) error {
	if s.Token.value == "" || s.Now == nil || s.Caps.Tokens <= 0 || s.Caps.Turns <= 0 || s.Caps.Timeout <= 0 {
		return errors.New("the run has no token, clock or caps")
	}
	if len(s.Arms) == 0 || !slices.Contains([]string{"pilot", "confirmatory"}, s.Phase) {
		return errors.New("the run has no arms or no phase")
	}
	for _, role := range Roles {
		if s.Steps[role] <= 0 {
			return fmt.Errorf("the budget of the role %s is missing", role)
		}
	}
	for _, name := range promptsOf(s.Arms, noRules) {
		if strings.TrimSpace(s.Prompts[name]) == "" {
			return fmt.Errorf("the prompt %s is missing", name)
		}
	}
	return nil
}
