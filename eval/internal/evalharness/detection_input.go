package evalharness

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

// detectionOptions are what the command was given.
type detectionOptions struct {
	coach, fixtures, repo, format string
	// packs are the hand-authored packs read as a row source; fixturesGiven says that --fixtures was passed, so that a
	// directory that is not there is an error and not just an empty cache.
	packs         []string
	fixturesGiven bool
}

// defaultPack is the hand-authored pack read when --pack is not given and the pack is there.
const defaultPack = "eval/fixtures/antipatterns"

// packFlag collects each --pack.
type packFlag struct{ packs *[]string }

func (p packFlag) String() string { return "" }

func (p packFlag) Set(value string) error {
	*p.packs = append(*p.packs, value)
	return nil
}

// defaultDetectionFixtures is where the generator caches fixtures: $XDG_CACHE_HOME/coach-eval/fixtures.
func defaultDetectionFixtures() string {
	if dir := os.Getenv("XDG_CACHE_HOME"); dir != "" {
		return filepath.Join(dir, "coach-eval", "fixtures")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cache", "coach-eval", "fixtures")
}

func parseDetectionOptions(args []string, stderr io.Writer) (detectionOptions, error) {
	var options detectionOptions
	flags := flag.NewFlagSet("coach-eval detection", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.StringVar(&options.coach, "coach", "", "the coach binary that scans the fixtures")
	flags.StringVar(&options.repo, "repo", "", "the checkout whose docs/ the rows' basis pointers name; by default the one that holds the working directory")
	flags.StringVar(&options.format, "format", "json", "json, the table of fixtures and rules, or markdown, the table of rules alone, as it is pasted into the readiness page")
	flags.Var(packFlag{&options.packs}, "pack", "a directory of hand-authored fixtures (#871) whose rows are read with the seeded ones, repeatable; by default eval/fixtures/antipatterns when it is there")
	flags.StringVar(&options.fixtures, "fixtures", defaultDetectionFixtures(), "the directory of cached fixtures, each holding manifest.json, base/ and mutated/")
	if err := flags.Parse(args); err != nil {
		return options, err
	}
	flags.Visit(func(f *flag.Flag) { options.fixturesGiven = options.fixturesGiven || f.Name == "fixtures" })
	return options.withDefaultPack().checked()
}

// checked refuses a run that has no usable coach or no git: a fixture that went unscanned would read as one that passed.
func (o detectionOptions) checked() (detectionOptions, error) {
	if o.format != "json" && o.format != "markdown" {
		return o, fmt.Errorf("--format is json or markdown, not %q", o.format)
	}
	if o.coach == "" {
		return o, fmt.Errorf("--coach names the coach binary that scans the fixtures")
	}
	coach, err := filepath.Abs(o.coach)
	if err != nil {
		return o, err
	}
	if _, err = os.Stat(coach); err != nil {
		return o, fmt.Errorf("the coach binary %s is not usable: %v", coach, err)
	}
	if _, err = exec.LookPath("git"); err != nil {
		return o, fmt.Errorf("git is not on PATH: each fixture is committed before it is scanned")
	}
	o.coach = coach
	return o, nil
}

// withDefaultPack names the default pack when no pack was given and it is there, which is the case in the checkout's root.
func (o detectionOptions) withDefaultPack() detectionOptions {
	if len(o.packs) == 0 {
		if info, err := os.Stat(defaultPack); err == nil && info.IsDir() {
			o.packs = []string{defaultPack}
		}
	}
	return o
}
