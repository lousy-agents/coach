package configauthoring

import (
	"fmt"
	"io"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

func printCoveragePreview(out io.Writer, discovered projectmodel.TSRootDiscoveryResult, layers []projectconfig.Layer, sources coverageSources) {
	dirs := discoveredDirectories(discovered)

	fmt.Fprintln(out, "Coverage preview:")
	for _, layer := range layers {
		prefixes := strings.Join(layer.Prefixes, ", ")
		if sources.compilerNotSet != "" {
			fmt.Fprintf(out, "  layer %q (prefixes: %s): files cannot be listed yet\n", layer.Name, prefixes)
			continue
		}
		if sources.undetermined != "" {
			fmt.Fprintf(out, "  layer %q (prefixes: %s): files could not be determined (%s); this preview does not mean the layer is empty\n", layer.Name, prefixes, sources.undetermined)
			continue
		}
		fmt.Fprintf(out, "  layer %q (prefixes: %s) matches: %s\n", layer.Name, prefixes, formatSourceList(matchingSourceFiles(layer, sources.files)))
	}

	if sources.compilerNotSet != "" {
		fmt.Fprintf(out, "  %s\n", sources.compilerNotSet)
	}
	uncovered := uncoveredDiscoveredDirectories(dirs, layers)
	fmt.Fprintf(out, "  discovered directories no declared layer matches: %s\n", formatStringList(uncovered))
}

func formatSourceList(files []string) string {
	if len(files) == 0 {
		return "(none tracked at HEAD)"
	}
	return strings.Join(files, ", ")
}

func formatStringList(items []string) string {
	if len(items) == 0 {
		return "(none)"
	}
	return strings.Join(items, ", ")
}
