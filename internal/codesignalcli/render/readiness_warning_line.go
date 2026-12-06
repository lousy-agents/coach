package render

import (
	"fmt"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

func renderReadinessWarningLine(b *strings.Builder, warning projectreadiness.Warning) {
	if warning.Code == projectreadiness.WarnCompilerDeclarationMismatch {
		fmt.Fprintf(b, "  %s (declared_version=%s found_version=%s declaration_origin=%s", terminalText(warning.Code), terminalText(warning.DeclaredVersion), terminalText(warning.FoundVersion), terminalText(warning.DeclarationOrigin))
		if warning.Root != "" {
			fmt.Fprintf(b, " root=%s", terminalText(warning.Root))
		}
		b.WriteString(")\n")
		return
	}
	if warning.Code == projectreadiness.WarnProjectCompilerNotRun {
		fmt.Fprintf(b, "  %s (%s)\n", terminalText(warning.Code), terminalText(projectreadiness.RefusalSentence(warning.Root, warning.Cause)))
		return
	}
	fmt.Fprintf(b, "  %s", terminalText(warning.Code))
	if warning.Root != "" {
		fmt.Fprintf(b, " (root=%s)", terminalText(warning.Root))
	}
	b.WriteString("\n")
}
