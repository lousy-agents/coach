package projectmodel

import (
	"io/fs"
	"path"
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

// withoutLinkedConfigs drops the config files the snapshot records as symbolic links, so the analyzer is never sent a
// link's text as a config, and returns the tsconfig files dropped. A source file that is a link is kept, as before.
func withoutLinkedConfigs(snapshot fs.FS, paths []string) (kept, linkedTSConfigs []string) {
	links, ok := snapshot.(symlinkReporter)
	if !ok {
		return paths, nil
	}
	for _, p := range paths {
		switch {
		case !links.IsSymlink(p) || !isTSSidecarConfigFile(path.Base(p)):
			kept = append(kept, p)
		case isTSConfigBasename(path.Base(p)):
			linkedTSConfigs = append(linkedTSConfigs, p)
		}
	}
	return kept, linkedTSConfigs
}
