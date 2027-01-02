package render

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/shellword"
	"github.com/lousy-agents/coach/internal/policyproposal"
)

type initOtherLanguage struct {
	Language string `json:"language"`
	Files    int    `json:"files"`
	Command  string `json:"command"`
}

func initOtherLanguages(outcome policyproposal.Outcome) []initOtherLanguage {
	others := []initOtherLanguage{}
	for _, other := range outcome.OtherLanguages {
		others = append(others, initOtherLanguage{Language: other.Language, Files: other.Files, Command: otherLanguageCommand(other)})
	}
	return others
}

func otherLanguageCommand(other policyproposal.OtherLanguage) string {
	return shellword.Join([]string{"coach", "codesignal", "--init", "--project-language", other.Language})
}

func languagesFound(outcome policyproposal.Outcome) string {
	named := []string{languageName(outcome.Language)}
	for _, other := range outcome.OtherLanguages {
		named = append(named, languageName(other.Language)+" also found")
	}
	return strings.Join(named, "; ")
}

func writeOtherLanguagesText(out *strings.Builder, others []policyproposal.OtherLanguage) {
	for _, other := range others {
		fmt.Fprintf(out, "Off: %s import rules (%d %s). Why: one policy reads one language.\n  Turn on: %s\n",
			languageName(other.Language), other.Files, plural(other.Files, "file", "files"), otherLanguageCommand(other))
	}
}

// prerequisiteStep is the one thing to do where an analysis could not start.
func prerequisiteStep(outcome policyproposal.Outcome) string {
	return shellword.Display(outcome.Missing.Instruction) + ", then run " + shellword.Join(outcome.InitWords) + " again."
}

// writeOtherLanguagesBlock is the other languages as a paragraph of their own.
func writeOtherLanguagesBlock(out *strings.Builder, others []policyproposal.OtherLanguage) {
	if len(others) == 0 {
		return
	}
	writeOtherLanguagesText(out, others)
	out.WriteString("\n")
}

func writePrerequisiteText(out *strings.Builder, outcome policyproposal.Outcome) {
	fmt.Fprintf(out, "Nothing was written.\n\n%s\nOff: import rules. Why: %s.\nOff: required layer. Why: it needs the import rules' layer names first.\n",
		fileChecksLine(outcome), shellword.Display(outcome.Reason))
	writeOtherLanguagesText(out, outcome.OtherLanguages)
	fmt.Fprintf(out, "\nNext: %s\n", prerequisiteStep(outcome))
}
