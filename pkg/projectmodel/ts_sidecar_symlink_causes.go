package projectmodel

import (
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/domain"
)

// DiagTSConfigSymlinkNotFollowed is raised, once per config, when the config's extends resolves through a path the revision
// records as a symbolic link, or when a tsconfig is itself such a link, which Coach does not follow.
const DiagTSConfigSymlinkNotFollowed = domain.DiagTSConfigSymlinkNotFollowed

// The analyzer's codes for a config it could not read or parse, and for an extends chain that returns to a config already on
// it (js/semantics/src/project-sidecar).
const (
	tsConfigDiagnosticCode = "ts_config_diagnostic"
	tsExtendsCycleCode     = "ts_extends_cycle"
)

// symlinkRefusal is one config Coach did not read because of a link: the config the cause is reported on, the path it was
// refused, and whether the refusal leaves the analysis incomplete.
type symlinkRefusal struct {
	cause      Diagnostic
	spec       string
	reached    string
	incomplete bool
}

// tsConfigSymlinkRefusals names each config the collected tsconfig files could not read because of a link. A refused
// extends always leaves the analysis incomplete, since which settings the base held cannot be known without reading it. A
// tsconfig that is itself a link, and that no extends reached, does so only when it governs a source file.
func tsConfigSymlinkRefusals(view fs.FS, collected, linkedTSConfigs, sources []string) []symlinkRefusal {
	refusals := extendsSymlinkRefusals(view, collected)
	for _, config := range linkedTSConfigs {
		if slices.ContainsFunc(refusals, func(r symlinkRefusal) bool { return r.reached == config }) {
			continue
		}
		refusals = append(refusals, symlinkRefusal{
			cause: Diagnostic{
				Code:    DiagTSConfigSymlinkNotFollowed,
				Path:    config,
				Message: config + " is a symbolic link Coach does not follow; this configuration was not read",
			},
			reached:    config,
			incomplete: governsSource(path.Dir(config), sources),
		})
	}
	return refusals
}

func extendsSymlinkRefusals(view fs.FS, collected []string) []symlinkRefusal {
	var refusals []symlinkRefusal
	for _, config := range collected {
		if !isTSConfigBasename(path.Base(config)) {
			continue
		}
		if refusal, ok := firstExtendsRefusal(view, config); ok {
			refusals = append(refusals, refusal)
		}
	}
	return refusals
}

// firstExtendsRefusal is the cause for the first extends spec of config whose resolution was refused a link.
func firstExtendsRefusal(view fs.FS, config string) (symlinkRefusal, bool) {
	for _, spec := range relativeExtendsSpecs(view, config) {
		reached, refused := firstRefusal(view, func(snapshot fs.FS) { resolveExtendsTarget(snapshot, path.Dir(config), spec) })
		if refused {
			return symlinkRefusal{
				cause: Diagnostic{
					Code:    DiagTSConfigSymlinkNotFollowed,
					Path:    config,
					Message: config + ` extends "` + spec + `" (` + reached + "), a symbolic link Coach does not follow; this configuration was not read",
				},
				spec:       spec,
				reached:    reached,
				incomplete: true,
			}, true
		}
	}
	return symlinkRefusal{}, false
}

func governsSource(directory string, sources []string) bool {
	return slices.ContainsFunc(sources, func(source string) bool {
		return isTypeScriptSource(source) && (directory == "." || strings.HasPrefix(source, directory+"/"))
	})
}
