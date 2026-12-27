package doctor

import "strings"

const noEmptyFileRemediation = " Do not create an empty file only to clear this finding."

// danglingTexts holds, for each cause, what follows the problem of the link's place, and what to do.
var danglingTexts = map[danglingCause]findingText{
	causeOfLink: {
		remediation: "Make the link lead to what it was meant for, or put that in the link's place. If it is gone for good, remove the link.",
	},
	causeLinkIgnored: {
		problem:     " Git ignores the link itself, so other clones do not have it unless someone adds it there.",
		remediation: "Point the link at a file or folder that exists, or remove it.",
	},
	causeLeadsToIgnored: {
		problem:     " Git ignores what the link leads to, so a clone has it only where someone puts it there.",
		remediation: "Create the ignored file or folder, or point the link at one that git tracks.",
	},
	causeOfLinkUndecided: {
		problem:     " Doctor could not tell whether git ignores the link or what it leads to, and a notice in this report says why.",
		remediation: "Check with `git check-ignore`. If git ignores what the link leads to, create it, or point the link at a file or folder that git tracks. Otherwise make the link lead to what it was meant for. If that is gone for good, remove the link.",
	},
	causeLeadsIntoSubmodule: {
		problem:     " The link leads into a git submodule that is not checked out: its folder is empty or not there.",
		remediation: checkOutRemediation + "make the link lead to a file outside it.",
	},
}

// withoutHook has the advice remove the hook that uses the link too, since what the hook was to do is lost with either.
func (p linkPlace) withoutHook(remediation string) string {
	advice, saysRemove := strings.CutSuffix(remediation, "remove the link.")
	if p.When != whenUsedByHook || !saysRemove {
		return remediation
	}
	return advice + "remove the link and the hook that uses it."
}

// danglingProblem says what a link to nothing at the place costs, in the words of the spec data.
func (p linkPlace) danglingProblem() string {
	problem := "This is a symbolic link that leads to nothing, so " + p.Agent
	if p.NeededBy != "" {
		return problem + " finds nothing here when " + p.NeededBy + " needs it."
	}
	problem += " loads no " + p.Loses + " from it"
	if !p.SaysSo {
		problem += " and says nothing"
	}
	problem += "."
	if p.Note != "" {
		problem += " " + p.Note
	}
	return problem
}
