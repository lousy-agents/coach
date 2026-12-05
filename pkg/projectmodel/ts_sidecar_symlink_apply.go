package projectmodel

import (
	"slices"
	"strings"
)

// applyTSConfigSymlinkRefusals adds each refusal's cause to the model and drops only what the refusal itself caused: an
// extends cycle that is the config extending itself, and a report that names the base it could not read, by its path or by
// the extends as written. Any other report, a syntax error of the config's own included, is kept.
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
	return model
}

// causedByRefusal is whether d only follows from r. The analyzer reports a base it could not read on the config at the
// head of the chain, which for a refusal in a base it reached through another extends is not the config r is reported on,
// so that report is matched by the path or spec it names, on any config; a self-extending cycle is matched on r's config.
func causedByRefusal(d Diagnostic, r symlinkRefusal) bool {
	switch d.Code {
	case tsExtendsCycleCode:
		return d.Path == r.cause.Path && strings.Contains(d.Message, "cycle: "+d.Path+" -> "+d.Path+";")
	case tsConfigDiagnosticCode:
		return strings.Contains(d.Message, "'"+r.reached+"'") || strings.Contains(d.Message, "'"+r.spec+"'")
	}
	return false
}
