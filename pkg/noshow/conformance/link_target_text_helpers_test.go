package conformance

import (
	"fmt"
	"strings"
)

// checkTargetText refuses link text the runner cannot stage the same way everywhere. "\\" and ":" are name
// characters, as the library reads them (consensus panel Q17), so a case that uses them requires posix_names.
func checkTargetText(link declaredLink) error {
	switch {
	case link.Target == "":
		return fmt.Errorf("link %q has an empty target", link.Path)
	case strings.HasPrefix(link.Target, "/"):
		return fmt.Errorf("link %q has an absolute target, which differs on every machine", link.Path)
	}
	return nil
}
