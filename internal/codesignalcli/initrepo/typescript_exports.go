package initrepo

import (
	"path"
	"strings"
)

// subpathsOf is one value for each subpath that exports names, leaving out files that are not code.
func subpathsOf(exports any) []any {
	object, _ := exports.(map[string]any)
	var subpaths []any
	for key, value := range object {
		if !strings.HasPrefix(key, ".") {
			return []any{exports}
		}
		if ext := path.Ext(key); ext != ".json" && ext != ".css" && value != nil {
			subpaths = append(subpaths, value)
		}
	}
	if object == nil {
		return []any{exports}
	}
	return subpaths
}

// targetsOf is the files that the standard conditions of one export value can select.
func targetsOf(value any) []string {
	switch typed := value.(type) {
	case string:
		return []string{typed}
	case map[string]any:
		var targets []string
		for _, condition := range standardConditions {
			targets = append(targets, targetsOf(typed[condition])...)
		}
		return targets
	default:
		return nil
	}
}
