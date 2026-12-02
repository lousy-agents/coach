package projectmodel

import (
	"slices"
	"strings"
)

// applyTSConfigSymlinkRefusals adds each refusal's cause to the model and drops only what the refusal itself caused for that
// config: an extends cycle that is the config extending itself, and a report that names the base it could not read, by its
// path or by the extends as written. Any
// other report on that config, a syntax error of its own included, is kept.
func applyTSConfigSymlinkRefusals(model Model, refusals []symlinkRefusal) Model {
	if len(refusals) == 0 {
		return model
	}
	kept := slices.DeleteFunc(slices.Clone(model.Coverage.Diagnostics), func(d Diagnostic) bool {
		return slices.ContainsFunc(refusals, func(r symlinkRefusal) bool { return causedByRefusal(d, r) })
	})
	for _, refusal := range refusals {
		kept = append(kept, refusal.cause)
		if refusal.incomplete {
			model.Coverage.Complete = false
		}
	}
	model.Coverage.Diagnostics = kept
	model.Coverage = canonicalCoverage(model.Coverage)
	return model
}

func causedByRefusal(d Diagnostic, r symlinkRefusal) bool {
	if d.Path != r.cause.Path {
		return false
	}
	switch d.Code {
	case tsExtendsCycleCode:
		return strings.Contains(d.Message, "cycle: "+d.Path+" -> "+d.Path+";")
	case tsConfigDiagnosticCode:
		return strings.Contains(d.Message, r.reached) || (r.spec != "" && strings.Contains(d.Message, "'"+r.spec+"'"))
	}
	return false
}
