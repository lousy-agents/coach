package conformance

import (
	"fmt"
	"regexp"
	"strings"
)

var volumeNamePattern = regexp.MustCompile(`^[A-Za-z]:`)

func checkTargetText(link declaredLink) error {
	switch {
	case link.Target == "":
		return fmt.Errorf("link %q has an empty target", link.Path)
	case strings.HasPrefix(link.Target, "/"):
		return fmt.Errorf("link %q has an absolute target, which differs on every machine", link.Path)
	case strings.Contains(link.Target, `\`):
		return fmt.Errorf("link %q has a backslash in its target, which platforms read differently", link.Path)
	case volumeNamePattern.MatchString(link.Target):
		return fmt.Errorf("link %q starts its target with a volume name", link.Path)
	}
	return nil
}
