package projectmodel

import (
	"io/fs"
	"sort"
)

// firstRefusal runs resolve against view with an empty record and returns the first path it was refused, if any.
func firstRefusal(view fs.FS, resolve func(fs.FS)) (string, bool) {
	refusing, ok := view.(linkRefusingFS)
	if !ok {
		resolve(view)
		return "", false
	}
	*refusing.refused = nil
	resolve(refusing)
	if len(*refusing.refused) == 0 {
		return "", false
	}
	return (*refusing.refused)[0], true
}

// hiddenTSConfigs are the tsconfig files view's listings left out because they are links, sorted.
func hiddenTSConfigs(view fs.FS) []string {
	refusing, ok := view.(linkRefusingFS)
	if !ok {
		return nil
	}
	hidden := make([]string, 0, len(*refusing.hiddenConfigs))
	for config := range *refusing.hiddenConfigs {
		hidden = append(hidden, config)
	}
	sort.Strings(hidden)
	return hidden
}
