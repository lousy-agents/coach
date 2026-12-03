package tstoolchain

import (
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/invocation"
	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
)

// NodeRuntimeRemedy is what a person does when no Node on PATH can be used: the cause, the supported majors, and the
// mise route with what it changes. Coach takes Node from PATH only (a mise-installed Node is not read from mise's own
// config the way the compiler is), so the route names the two ways such a Node reaches PATH. The scan shown behind
// `mise exec --` names policy as the scan does.
func NodeRuntimeRemedy(policy policyref.Ref) string {
	majors := strings.Join(SupportedNodeMajorsCopy(), " or ")
	pin := "node@" + SupportedNodeMajorsCopy()[0]
	return "Coach runs on Node " + majors + " and looks for Node on PATH only; no Node on PATH can be used.\n" +
		"Put Node " + majors + " on PATH, then rerun. With mise, run:\n" +
		"  mise use -g " + pin + "\n" +
		"That changes your global mise config and no file in this project; Coach changes no files in this project.\n" +
		"A Node that mise installed is not on PATH until mise is activated in your shell (bash: eval \"$(mise activate bash)\"; other shells: https://mise.jdx.dev/getting-started.html), or until you run Coach through mise exec:\n" +
		"  mise exec -- " + invocation.Command{Mode: invocation.Scan, Policy: policy}.Phrase("")
}
