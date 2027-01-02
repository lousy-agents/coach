package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/lousy-agents/coach/internal/codesignalcli/initrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/render"
	"github.com/lousy-agents/coach/internal/policyproposal"
)

const initDiagnosticPrefix = "coach codesignal --init: "

// runInit opens no prompt and reads no terminal: what it writes, it writes only because --output named it.
func runInit(dir string, f codesignalFlags, stdout, stderr *os.File) int {
	repository, err := initrepo.Open(dir)
	if err != nil {
		return reportInitFailure(stderr, err)
	}
	outcome, err := policyproposal.Init(repository, policyproposal.Request{Language: f.languageFlag().named(), Output: f.output})
	if err != nil {
		return reportInitFailure(stderr, err)
	}
	if err := initRenderer(f.format)(stdout, outcome); err != nil {
		return reportInitFailure(stderr, err)
	}
	return 0
}

func initRenderer(format string) func(io.Writer, policyproposal.Outcome) error {
	if format == "json" {
		return render.InitJSON
	}
	return render.InitText
}

func reportInitFailure(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "%s%s\n", initDiagnosticPrefix, err)
	if errors.As(err, new(*policyproposal.UsageError)) {
		return 2
	}
	return 1
}
