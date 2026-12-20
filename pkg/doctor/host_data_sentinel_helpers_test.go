package doctor_test

import (
	"path"
)

// packageSentinels returns, for each package directory, its error sentinels: package variables named Err that
// errors.New makes and that nothing assigns again, so a formatter given one writes text the library wrote (review
// round 4, R4-L1).
func packageSentinels(sources []goSource) map[string]map[string]bool {
	sentinels := map[string]map[string]bool{}
	for _, source := range sources {
		dir := path.Dir(source.rel)
		if sentinels[dir] == nil {
			sentinels[dir] = map[string]bool{}
		}
		for _, name := range madeSentinels(source.file) {
			sentinels[dir][name] = true
		}
	}
	for _, source := range sources {
		for _, name := range reassignedNames(source.file) {
			delete(sentinels[path.Dir(source.rel)], name)
		}
	}
	return sentinels
}
