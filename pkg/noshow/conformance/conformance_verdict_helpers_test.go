package conformance

import "fmt"

// nonConformance names each case that needs a capability this platform lacks. A run that had to skip any stage is
// not conformant, even when every stage that ran passed.
func nonConformance(casesRoot string, linksSupported bool) []string {
	if linksSupported {
		return nil
	}
	names, err := caseNames(casesRoot)
	if err != nil {
		return []string{err.Error()}
	}
	var reasons []string
	for _, name := range names {
		loaded, err := loadCase(casePath(casesRoot, name))
		if err == nil && loaded.spec.needsSymlinks() {
			reasons = append(reasons, fmt.Sprintf(
				"case %q skipped its osfs stage: this platform cannot create symbolic links, so the run is not conformant", name))
		}
	}
	return reasons
}
