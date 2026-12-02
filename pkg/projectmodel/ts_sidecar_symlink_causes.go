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

// symlinkRefusal is one config Coach did not read because of a link: the cause, reported on the config that reached it, the
// extends as written, the path refused, and whether the refusal itself leaves the analysis incomplete. A refused extends
// needs no mark of its own, because the analyzer cannot read that base and reports the analysis incomplete already.
type symlinkRefusal struct {
	cause      Diagnostic
	spec       string
	reached    string
	incomplete bool
}

// tsConfigSymlinkRefusals names each config the collected tsconfig files could not read because of a link. A tsconfig that
// is itself a link, and that no extends reached, leaves the analysis incomplete only when it governs a source file.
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
		if path.Base(config) == "package.json" {
			continue
		}
		refusals = append(refusals, extendsRefusals(view, config)...)
	}
	return refusals
}

// extendsRefusals is the cause for each extends spec of config whose resolution was refused a link.
func extendsRefusals(view fs.FS, config string) []symlinkRefusal {
	var refusals []symlinkRefusal
	for _, spec := range relativeExtendsSpecs(view, config) {
		refused, ok := firstRefusal(view, func(snapshot fs.FS) bool {
			_, resolved := resolveExtendsTarget(snapshot, path.Dir(config), spec)
			return resolved && !stopsAtALink(spec)
		})
		if !ok {
			continue
		}
		refusals = append(refusals, symlinkRefusal{
			cause: Diagnostic{
				Code:    DiagTSConfigSymlinkNotFollowed,
				Path:    config,
				Message: config + ` reaches "` + spec + `" through the symbolic link ` + refused.link + ", which Coach does not follow; this configuration was not read",
			},
			spec:    spec,
			reached: refused.reached,
		})
	}
	return refusals
}

func governsSource(directory string, sources []string) bool {
	return slices.ContainsFunc(sources, func(source string) bool {
		return isTypeScriptSource(source) && (directory == "." || strings.HasPrefix(source, directory+"/"))
	})
}

// stopsAtALink is whether any link spec's resolution runs into ends it: for "." and "..", the analyzer reads a linked
// package.json, or a linked file its tsconfig field names, as the link's text and stops there (#1166), where the refusing
// view would fall back to the next candidate. An explicit path's candidates are separate files, so only a resolution that
// read none of them was refused.
func stopsAtALink(spec string) bool { return spec == "." || spec == ".." }
