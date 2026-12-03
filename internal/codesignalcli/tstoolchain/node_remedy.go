package tstoolchain

import (
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/invocation"
	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
)

// ScanNodeRuntimeRemedy is the scan's remedy when no Node on PATH can be used. The scan knows the scan that was run, so
// it names the bash activation line and that scan, with its policy, behind `mise exec --`.
func ScanNodeRuntimeRemedy(policy policyref.Ref) string {
	return nodeRuntimeCause() +
		"Then activate mise in your shell (bash: eval \"$(mise activate bash)\"; other shells: https://mise.jdx.dev/getting-started.html), or run Coach through mise exec:\n" +
		"  mise exec -- " + invocation.Command{Mode: invocation.Scan, Policy: policy}.Phrase("")
}

// NodeRuntimeRemedy is the same remedy for --check-project's install_supported_runtime step. It names no command to
// paste: the step cannot know which policy the person's own scan reads, and a scan named without it would judge another.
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
