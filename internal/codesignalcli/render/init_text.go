package render

import (
	"fmt"
	"io"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/shellword"
	"github.com/lousy-agents/coach/internal/policyproposal"
)

const initPolicyDefinition = "A policy is a file that lists your layers (named groups of directories) and the imports\nbetween them that are not allowed.\n"

// InitText writes the report of coach codesignal --init for a person.
func InitText(w io.Writer, outcome policyproposal.Outcome) error {
	var out strings.Builder
	fmt.Fprintf(&out, "coach codesignal --init: status %s (commit %.7s, %s)\n", outcome.Status, outcome.Revision, languagesFound(outcome))
	switch outcome.Status {
	case policyproposal.StatusProposed:
		writeProposalText(&out, outcome)
	case policyproposal.StatusNoRules:
		fmt.Fprintf(&out, "Nothing was written.\n\n%s\nOff: import rules. Why: %s.\nOff: required layer. Why: it needs the names of the layers first.\n",
			fileChecksLine(outcome), shellword.Display(outcome.Reason))
		writeOtherLanguagesText(&out, outcome.OtherLanguages)
		writeUnproposedText(&out, outcome)
		fmt.Fprintf(&out, "\nNext: %s\n", shellword.Join(outcome.NextAction.Words))
	case policyproposal.StatusNeedsPrerequisite:
		writePrerequisiteText(&out, outcome)
	default:
		fmt.Fprintf(&out, "Nothing was written. A policy is already at %s.\n", shellword.Display(outcome.PolicyPath))
		writeOtherLanguagesText(&out, outcome.OtherLanguages)
		fmt.Fprintf(&out, "Next: %s\n", shellword.Join(outcome.NextAction.Words))
	}
	_, err := io.WriteString(w, out.String())
	return err
}

func fileChecksLine(outcome policyproposal.Outcome) string {
	return fmt.Sprintf("Always on: %d file checks. They need no policy.", len(outcome.FileRules))
}

func writeProposalText(out *strings.Builder, outcome policyproposal.Outcome) {
	switch {
	case outcome.Written == "":
		out.WriteString("Nothing was written and nothing is in effect.\n")
	case policyproposal.LoadedByDefaultScan(outcome.Written):
		fmt.Fprintf(out, "Wrote %s. It is in effect now.\n", shellword.Display(outcome.Written))
	default:
		fmt.Fprintf(out, "Wrote %s. A scan reads it only when told to.\n", shellword.Display(outcome.Written))
	}
	fmt.Fprintf(out, "\n%s\n%s\n\n", initPolicyDefinition, fileChecksLine(outcome))
	writeIncompleteText(out, outcome.Verification)
	writeRulesText(out, outcome.Rules)
	writeUnproposedText(out, outcome)
	fmt.Fprintf(out, "\nOff: required layer (a layer that every route handler must pass through to reach the database).\n  Why: %s.\n"+
		"  Until it is set, a handler that calls the database directly is not reported.\n  Turn on: %s\n\n", requiredLayerReason, requiredLayerTurnOn(outcome))
	writeOtherLanguagesBlock(out, outcome.OtherLanguages)
	writeRuleBreaksText(out, outcome, brokenRuleState(outcome.Written))
	out.WriteString("Next: a person decides whether to adopt these rules. If you are an agent, show this list and stop.\n")
	writeAdoptionSteps(out, outcome)
}

func writeIncompleteText(out *strings.Builder, verification *policyproposal.Verification) {
	if verification.Complete {
		return
	}
	for _, cause := range verification.Causes {
		fmt.Fprintf(out, "Incomplete: %s\n", shellword.Display(cause))
	}
	out.WriteString("The check of these rules did not cover the whole project.\n\n")
}

// brokenRuleState is where a broken rule stands, which depends on what was written.
func brokenRuleState(written string) string {
	switch {
	case written == "":
		return "The rule it breaks is proposed and not adopted."
	case policyproposal.LoadedByDefaultScan(written):
		return "The rule it breaks is in effect now."
	default:
		return "A scan applies the rule it breaks only when told to read the file."
	}
}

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
	case verification.Complete && len(outcome.UnfollowedPackages) == 0:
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

func writeAdoptionSteps(out *strings.Builder, outcome policyproposal.Outcome) {
	file := outcome.Written
	if file == "" {
		file = outcome.PolicyPath
		heading := "To adopt (the rules take effect as soon as the file exists):"
		if !policyproposal.LoadedByDefaultScan(file) {
			heading = "To adopt:"
		}
		fmt.Fprintf(out, "%s\n  %s --output %s\n", heading, shellword.Join(outcome.InitWords), shellword.Word(file))
	} else {
		out.WriteString("To adopt:\n")
	}
	fmt.Fprintf(out, "  git add %s && git commit -m \"Add Coach policy\"\n", shellword.Word(file))
	if !policyproposal.LoadedByDefaultScan(file) {
		fmt.Fprintf(out, "Then scan with it:\n  %s\n", shellword.Join(policyproposal.ScanWords(file)))
	}
}

func languageName(language string) string {
	if language == "typescript" {
		return "TypeScript"
	}
	return "Go"
}
