package noshow_test

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/lousy-agents/coach/pkg/noshow"
	"github.com/lousy-agents/coach/pkg/noshow/osfs"
)

// Check a repository on disk. The one here has a CLAUDE.md that imports docs/style.md and links to docs/deploy.md, and
// neither file exists. Always set a deadline: noshow has no clock of its own, so only the context stops a run after a time.
func ExampleRun() {
	repository, err := osfs.Open("testdata/webshop")
	if err != nil {
		log.Fatal(err)
	}
	defer repository.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	report, err := noshow.Run(ctx, noshow.Input{FS: repository, ParallelReads: true})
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
	// noshow/malformed-claude-import "CLAUDE.md" line 3: "docs/style.md" (blocking: true)
	// noshow/broken-reference "CLAUDE.md" line 6: "docs/deploy.md" (blocking: false)
	// complete: true
}
