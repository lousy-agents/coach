package render

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/shellword"
	"github.com/lousy-agents/coach/internal/policyproposal"
)

func writeRuleBreaksText(out *strings.Builder, outcome policyproposal.Outcome, ruleState string) {
	verification := outcome.Verification
	writeUnfollowedText(out, outcome.UnfollowedPackages)
	switch {
	case len(verification.Findings) > 0:
		fmt.Fprintf(out, "Rule breaks at this commit: %d.\n", len(verification.Findings))
		for _, finding := range verification.Findings {
			fmt.Fprintf(out, "  %s:%d breaks \"%s must not import %s\". %s\n",
				shellword.Display(finding.Path), finding.Line, shellword.Display(finding.From), shellword.Display(finding.To), ruleState)
		}
		out.WriteString("\n")
	case verification.Complete && len(outcome.UnfollowedPackages) == 0 && outcome.NotFollowed.Count == 0:
		out.WriteString("Rule breaks at this commit: 0. That is expected, because the rules copy today's imports.\n" +
			"They can forbid an import you want, or miss one you do not want.\n\n")
	}
}

func writeUnfollowedText(out *strings.Builder, packages []string) {
	if len(packages) == 0 {
		return
	}
	names := make([]string, len(packages))
	for i, name := range packages {
		names[i] = shellword.Display(name)
	}
	fmt.Fprintf(out, "Not followed: imports of %s by name, which do not lead to committed source, as where package.json points\n"+
		"at build output. No rule forbids such an import, and a scan does not see one.\n\n", strings.Join(names, ", "))
}
