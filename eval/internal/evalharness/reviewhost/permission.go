package reviewhost

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Permission is the owner's decision 15.15: without it no agent runs. Only the owner writes it, and the caps come from
// nowhere else.
type Permission struct {
	SchemaVersion string           `json:"schema_version"`
	Decision      string           `json:"decision"`
	Permitted     bool             `json:"permitted"`
	DecidedBy     string           `json:"decided_by"`
	DecidedOn     string           `json:"decided_on"`
	Basis         string           `json:"basis"`
	Sources       []map[string]any `json:"sources"`
	Account       string           `json:"account"`
	Covers        []string         `json:"covers"`
	Model         string           `json:"model"`
	Effort        string           `json:"effort"`
	// Models takes the place of Model and Effort when a study compares models.
	Models           []ModelEffort  `json:"models,omitempty"`
	Caps             PermissionCaps `json:"caps"`
	WeeklyTrials     int            `json:"weekly_trials"`
	OnUsageLimit     string         `json:"on_usage_limit"`
	PauseAtPlanUsage float64        `json:"pause_at_plan_usage"`
	Expires          string         `json:"expires"`
}

type PermissionCaps struct {
	Trials         int     `json:"trials"`
	TokensTotal    int64   `json:"tokens_total"`
	TokensPerRun   int64   `json:"tokens_per_run"`
	TurnsPerRun    int     `json:"turns_per_run"`
	TimeoutSeconds int     `json:"timeout_seconds"`
	RunHours       float64 `json:"run_hours"`
	ParallelRuns   int     `json:"parallel_runs"`
	UsageCredits   bool    `json:"usage_credits"`
}

const permissionPath = "eval/protocol/decisions/15.15.json"

// ErrNotPermitted means that the owner's record does not allow a run. Commands exit with 2.
var ErrNotPermitted = errors.New("decision 15.15 does not permit a run")

// LoadPermission reads the record as it is committed in the checkout.
func LoadPermission(ctx context.Context, checkout string, now time.Time) (Permission, error) {
	refuse := func(reason string) (Permission, error) {
		return Permission{}, fmt.Errorf("%w: %s", ErrNotPermitted, reason)
	}
	committed, err := gitOutput(ctx, checkout, "show", "HEAD:"+permissionPath)
	if err != nil {
		return refuse(permissionPath + " is not committed on this checkout's branch. Only the owner writes it")
	}
	onDisk, err := os.ReadFile(filepath.Join(checkout, filepath.FromSlash(permissionPath)))
	if err != nil || string(onDisk) != committed {
		return refuse(permissionPath + " differs from its committed version")
	}
	var permission Permission
	decoder := json.NewDecoder(bytes.NewReader(onDisk))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&permission); err != nil {
		return refuse(err.Error())
	}
	if err := permission.check(now); err != nil {
		return refuse(err.Error())
	}
	return permission, nil
}

func (p Permission) check(now time.Time) error {
	expires, err := time.Parse(time.DateOnly, p.Expires)
	switch {
	case p.SchemaVersion != "1" || p.Decision != "15.15":
		return errors.New("it is not a version 1 record of decision 15.15")
	case !p.Permitted:
		return errors.New("permitted is false")
	case p.DecidedBy == "" || p.DecidedOn == "" || p.Basis == "" || p.Account == "":
		return errors.New("it does not say who decided, when, on what basis or for which account")
	case !slices.Contains(p.Covers, "author") || len(p.Models) == 0 && !slices.Contains(p.Covers, "blind_reviewer"):
		return errors.New("covers has to name author and blind_reviewer")
	case len(p.Models) == 0 && (p.Model == "" || p.Effort == ""):
		return errors.New("the model or the effort is missing")
	case len(p.Models) > 0 && (p.Model != "" || p.Effort != ""):
		return errors.New("it names models, and beside them a model or an effort of its own")
	case p.OnUsageLimit != "pause_and_resume" || p.PauseAtPlanUsage <= 0 || p.PauseAtPlanUsage > 1:
		return errors.New("on_usage_limit has to be pause_and_resume, and pause_at_plan_usage between 0 and 1")
	case err != nil:
		return errors.New("expires is not a date")
	case !now.Before(expires):
		return fmt.Errorf("it expired at the start of %s (UTC)", p.Expires)
	}
	return p.Caps.check()
}

func (c PermissionCaps) check() error {
	if c.Trials <= 0 || c.TokensTotal <= 0 || c.TokensPerRun <= 0 || c.TurnsPerRun <= 0 || c.TimeoutSeconds <= 0 || c.RunHours <= 0 || c.ParallelRuns <= 0 {
		return errors.New("a cap is missing or not above zero")
	}
	if c.UsageCredits {
		return errors.New("usage_credits is true, and the study never uses paid usage")
	}
	return nil
}

// given says whether there is a record. Without one the check of the permission has failed already.
func (p Permission) given() bool { return p.Decision != "" }

// sameGrant ignores corrections, which give nothing new.
func (p Permission) sameGrant(other Permission) bool {
	return p.Decision == other.Decision && p.Account == other.Account && p.DecidedOn == other.DecidedOn
}

func (p Permission) expiry() time.Time {
	expires, _ := time.Parse(time.DateOnly, p.Expires)
	return expires
}

// apiKeyVariables would make an agent, or a person's own tests on this computer, use something other than the login.
var apiKeyVariables = []string{"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "CLAUDE_CODE_USE_BEDROCK", "CLAUDE_CODE_USE_VERTEX"}

// CheckNoAPIKey refuses a run while an API key is set, and names the variable but never its value.
func CheckNoAPIKey(getenv func(string) string) error {
	for _, name := range apiKeyVariables {
		if getenv(name) != "" {
			return fmt.Errorf("%s is set. The study uses the subscription login only. Run: unset %s", name, name)
		}
	}
	return nil
}
