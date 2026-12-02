//go:build coachstubcompilers

package main

import "github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"

// buildMarker tells this build from the released one when it is asked for its version.
const buildMarker = "+stubcompilers"

// compilerDigests is the published packages and the stubs and variants that the acceptance suite installs. Only that suite
// builds with the tag, into a temporary directory of its own.
func compilerDigests() tstoolchain.DigestSource { return tstoolchain.PublishedAndStubDigests }
