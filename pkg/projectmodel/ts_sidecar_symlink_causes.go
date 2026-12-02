package projectmodel

import (
	"io/fs"

	"github.com/lousy-agents/coach/pkg/domain"
	"path"
	"slices"
)

// DiagTSConfigSymlinkNotFollowed is raised, once per config, when resolving the config's extends runs into a path the
// revision records as a symbolic link, which Coach does not follow.
const DiagTSConfigSymlinkNotFollowed = domain.DiagTSConfigSymlinkNotFollowed

// The analyzer's codes for a config it could not read or parse, and for an extends chain that returns to a config already on
// it (js/semantics/src/project-sidecar).
const (
	tsConfigDiagnosticCode = "ts_config_diagnostic"
	tsExtendsCycleCode     = "ts_extends_cycle"
)

// tsConfigSymlinkCauses names each collected config whose extends resolution was refused a symbolic link, with the first
// path it was refused.
func tsConfigSymlinkCauses(view fs.FS, collected []string) []Diagnostic {
	causes, reached := extendsSymlinkCauses(view, collected)
	for _, config := range hiddenTSConfigs(view) {
		if !reached[config] {
			causes = append(causes, Diagnostic{
				Code:    DiagTSConfigSymlinkNotFollowed,
				Path:    config,
				Message: config + " is a symbolic link, which Coach does not follow, so it was not read",
			})
		}
	}
	return causes
}

// extendsSymlinkCauses names each collected config whose extends resolution was refused a link, and returns the paths
// those resolutions reached, so a link already named as reached is not named again on its own.
func extendsSymlinkCauses(view fs.FS, collected []string) ([]Diagnostic, map[string]bool) {
	var causes []Diagnostic
	reached := map[string]bool{}
	for _, config := range collected {
		if !isTSConfigBasename(path.Base(config)) {
			continue
		}
		link, refused := firstRefusal(view, func(snapshot fs.FS) { extendsTargetsOf(snapshot, config) })
		if refused {
			reached[link] = true
			causes = append(causes, Diagnostic{
				Code:    DiagTSConfigSymlinkNotFollowed,
				Path:    config,
				Message: config + " reaches " + link + " through a symbolic link, which Coach does not follow, so the configuration it extends was not read",
			})
		}
	}
	return causes, reached
}

// applyTSConfigSymlinkCauses adds causes to the model and drops what follows only from them: a config whose base was not
// read can be reported by the analyzer as unreadable, as a parse error of the link text, or as extending itself, and none
// of that is true of the config the user wrote.
func applyTSConfigSymlinkCauses(model Model, causes []Diagnostic) Model {
	if len(causes) == 0 {
		return model
	}
	refused := make([]string, 0, len(causes))
	for _, cause := range causes {
		refused = append(refused, cause.Path)
	}
	kept := slices.DeleteFunc(slices.Clone(model.Coverage.Diagnostics), func(d Diagnostic) bool {
		return (d.Code == tsConfigDiagnosticCode || d.Code == tsExtendsCycleCode) && slices.Contains(refused, d.Path)
	})
	model.Coverage.Complete = false
	model.Coverage.Diagnostics = append(kept, causes...)
	model.Coverage = canonicalCoverage(model.Coverage)
	return model
}
