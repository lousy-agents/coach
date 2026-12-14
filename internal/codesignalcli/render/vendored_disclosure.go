package render

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

// vendoredReason is sourcescope.Vendored; render does not import the adapter ring that owns it.
const vendoredReason = "vendored"

// renderVendoredDisclosure keeps a report whose only findings were vendored from reading as a clean result.
func renderVendoredDisclosure(b *strings.Builder, coverage *codesignal.Coverage) {
	if coverage == nil {
		return
	}
	var withheld int
	for _, group := range coverage.Excluded {
		if group.Reason == vendoredReason {
			withheld += group.Count
		}
	}
	if withheld == 0 {
		return
	}
	noun := "files"
	if withheld == 1 {
		noun = "file"
	}
	fmt.Fprintf(b, "vendored: %d %s withheld; --scope all includes them\n", withheld, noun)
}
