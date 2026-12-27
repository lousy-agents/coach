package doctor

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
	causeLeadsIntoSubmodule: {
		problem:     " The link leads into a git submodule that is not checked out: its folder is empty or not there.",
		remediation: checkOutRemediation + "make the link lead to a file outside it.",
	},
}

// danglingProblem says what a link to nothing at the place costs, in the words of the spec data.
func (p linkPlace) danglingProblem() string {
	problem := "This is a symbolic link that leads to nothing, so " + p.Agent + " loads no " + p.Loses + " from it and says nothing."
	if p.Note != "" {
		problem += " " + p.Note
	}
	return problem
}
