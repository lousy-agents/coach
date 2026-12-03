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
	return "Coach runs on Node " + majors + " and found none on PATH it can use. " +
		"Coach looks for Node on PATH only; a mise-installed Node is not on PATH until mise is activated in the shell or the command is run through `mise exec --`.\n" +
		"Put Node " + majors + " on PATH, then rerun. With mise, run:\n" +
		"  mise use -g " + pin + "\n" +
		"That changes your global mise config and no file in this project; Coach changes no files in this project.\n" +
		"Then activate mise in your shell (bash: eval \"$(mise activate bash)\"; other shells: https://mise.jdx.dev/getting-started.html), or run Coach through mise exec:\n" +
		"  mise exec -- " + invocation.Command{Mode: invocation.Scan, Policy: policy}.Phrase("")
}
