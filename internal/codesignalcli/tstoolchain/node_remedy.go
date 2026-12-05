package tstoolchain

import (
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/invocation"
	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
)

// ScanNodeRuntimeRemedy is the scan's remedy when no Node on PATH can be used. The scan knows the policy it read, so it
// names the bash activation line and a baseline scan of that policy behind `mise exec --`; a policy whose name cannot be
// printed gets --check-project's wording, since the withheld sentence is no command to put behind it.
func ScanNodeRuntimeRemedy(policy policyref.Ref) string {
	scan := invocation.Command{Mode: invocation.Scan, Policy: policy}
	if !scan.Printable() {
		return NodeRuntimeRemedy()
	}
	return nodeRuntimeCause() +
		"Then activate mise in your shell (bash: eval \"$(mise activate bash)\"; other shells: https://mise.jdx.dev/getting-started.html), or run Coach through mise exec:\n" +
		"  mise exec -- " + scan.Phrase("")
}

// NodeRuntimeRemedy is the same remedy for --check-project's install_supported_runtime step. It names no coach command:
// the step cannot know which policy the person's own scan reads, and a scan named without it would judge another.
func NodeRuntimeRemedy() string {
	return nodeRuntimeCause() +
		"Then activate mise in your shell (https://mise.jdx.dev/getting-started.html), or run Coach through mise exec by putting `mise exec --` in front of the coach command."
}

// nodeRuntimeCause says why no Node can be used and the mise route with what it changes. Coach takes Node from PATH only
// (a mise-installed Node is not read from mise's own config the way the compiler is).
func nodeRuntimeCause() string {
	majors := strings.Join(SupportedNodeMajorsCopy(), " or ")
	pin := "node@" + SupportedNodeMajorsCopy()[0]
	return "Coach runs on Node " + majors + " and found none on PATH it can use. " +
		"Coach looks for Node on PATH only; a mise-installed Node is not on PATH until mise is activated in the shell or the command is run through `mise exec --`.\n" +
		"Put Node " + majors + " on PATH, then rerun. With mise, run:\n" +
		"  mise use -g " + pin + "\n" +
		"That changes your global mise config and no file in this project; Coach changes no files in this project.\n"
}
