package doctor_test

import (
	"context"
	"fmt"
	"log"

	"github.com/lousy-agents/coach/pkg/doctor"
	"github.com/lousy-agents/coach/pkg/doctor/osfs"
)

// Check a repository on disk. The one here has a CLAUDE.md that imports docs/style.md and links to docs/deploy.md, and
// neither file exists.
func ExampleRun() {
	repository, err := osfs.Open("testdata/webshop")
	if err != nil {
		log.Fatal(err)
	}
	defer repository.Close()

	report, err := doctor.Run(context.Background(), doctor.Input{FS: repository})
	if err != nil {
		log.Fatal(err)
	}

	for _, finding := range report.Findings {
		line := 0 // A finding about a whole file has no Range.
		if finding.Range != nil {
			line = finding.Range.StartLine
		}
		fmt.Printf("%s %q line %d: %q (blocking: %t)\n",
			finding.RuleID, finding.Path, line, finding.Subject.Text, finding.Blocking)
	}
	fmt.Println("complete:", report.Complete)
	// Output:
	// doctor/malformed-claude-import "CLAUDE.md" line 3: "docs/style.md" (blocking: true)
	// doctor/broken-reference "CLAUDE.md" line 6: "docs/deploy.md" (blocking: false)
	// complete: true
}
