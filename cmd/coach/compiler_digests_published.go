//go:build !coachstubcompilers

package main

import "github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"

// buildMarker is what a build that accepts more than the published packages appends to its version; this one does not.
const buildMarker = ""

// compilerDigests is the packages npm publishes, and nothing else. It is the build every user runs.
func compilerDigests() tstoolchain.DigestSource { return tstoolchain.PublishedDigests }
