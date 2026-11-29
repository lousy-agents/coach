package projectmodel

import "fmt"

// A Go layer's prefixes name packages and a TypeScript layer's name files and directories, so each language says
// what the layer found nothing of in its own noun.
const (
	goRequiredLayerUnmatched = "matched no package"
	tsRequiredLayerUnmatched = "has no file under its prefixes"
)

func requiredLayerUnmatchedDiagnostic(layer BypassLayer, unmatched string) Diagnostic {
	return Diagnostic{
		Code:    DiagLayerBypassRequiredLayerUnmatched,
		Message: fmt.Sprintf("required_layer %q %s in the analysed program, so no layer-bypass search ran: correct its prefixes in the policy, or add the layer", layer.Name, unmatched),
	}
}
