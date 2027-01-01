package conformance

import (
	"flag"
	"testing"
)

var proposeDir = flag.String("propose-dir", "", "absolute folder to write each case's current report to, for review")

// TestProposeReports writes the library's current report for every case to the empty folder -propose-dir names, for
// review before anyone copies it into expected.json by hand. Without -propose-dir it does nothing.
func TestProposeReports(t *testing.T) {
	if *proposeDir == "" {
		t.Skip("set -propose-dir to an empty folder to write proposed reports")
	}
	linksSupported, err := canCreateSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	options := runnerOptions{linksSupported: linksSupported, nonUTF8Names: nonUTF8NamesHere(), posixNames: posixNamesHere(), tempDir: t.TempDir}
	if err := proposeReports(casesRoot, *proposeDir, options); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote proposed reports to %s; compare each with its case's expected.json, which only the maintainer edits", *proposeDir)
}
