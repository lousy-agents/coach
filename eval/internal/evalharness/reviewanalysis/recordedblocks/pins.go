package recordedblocks

import (
	"fmt"
	"maps"
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
)

// Pins are the versions that the protocol fixes. Images has one hash per language.
type Pins struct {
	Coach            CoachPin          `json:"coach"`
	HookScriptSHA256 string            `json:"hook_script_sha256"`
	TypeScript       string            `json:"typescript"`
	CLIVersion       string            `json:"cli_version"`
	Model            string            `json:"model"`
	Effort           string            `json:"effort"`
	GeneratorVersion string            `json:"generator_version"`
	Images           map[string]string `json:"images"`
	Prompts          map[string]string `json:"prompts_sha256"`
	Detectors        map[string]string `json:"detectors"`
	RealRepositories string            `json:"real_repositories_sha256"`
}

// CoachPin is one build of coach. BinarySHA256 is by processor, because the host's is not known before the freeze.
type CoachPin struct {
	Version      string            `json:"version"`
	Commit       string            `json:"commit"`
	BinarySHA256 map[string]string `json:"binary_sha256"`
}

func (c CoachPin) built(ran reviewrecords.CoachBuild) bool {
	return ran.Version == c.Version && ran.Commit == c.Commit && slices.Contains(slices.Collect(maps.Values(c.BinarySHA256)), ran.BinarySHA256)
}

func (p Pins) check(language string, ran reviewrecords.Versions) error {
	for name, same := range map[string]bool{
		"coach":           p.Coach.built(ran.Coach),
		"the hook script": ran.HookScriptSHA256 == p.HookScriptSHA256,
		"TypeScript":      ran.TypeScript == p.TypeScript,
		"the agent":       ran.Solver.Version == p.CLIVersion && ran.Solver.Model == p.Model && ran.Solver.Effort == p.Effort,
		"the generator":   ran.GeneratorVersion == p.GeneratorVersion,
		"the image":       ran.ImageSHA256 == p.Images[language],
		"the prompts":     len(ran.Prompts) > 0 && unpinned(ran.Prompts, p.Prompts) == "",
	} {
		if !same {
			return fmt.Errorf("%s is not what the protocol pins", name)
		}
	}
	return nil
}

// unpinned names a used version that is not pinned. A step lists only what it used, so what is missing is no fault.
func unpinned(used, pinned map[string]string) string {
	for name, version := range used {
		if pinned[name] != version {
			return name
		}
	}
	return ""
}
