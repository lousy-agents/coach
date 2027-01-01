package projectmodel

import "io/fs"

// overWalk counts one walk entry and reports whether it is over the ceiling.
func (d *goProjectDiscovery) overWalk(budgets GoBudgets) bool {
	d.walked++
	return budgets.MaxWalkEntries > 0 && d.walked > budgets.MaxWalkEntries
}

// overManifestCount counts one manifest and reports whether it is over the limit.
func (d *goProjectDiscovery) overManifestCount(budgets GoBudgets) bool {
	d.manifestsSeen++
	return budgets.MaxManifestFiles > 0 && d.manifestsSeen > budgets.MaxManifestFiles
}

func (d *goProjectDiscovery) overManifestBytes(budgets GoBudgets) bool {
	return budgets.MaxManifestBytes > 0 && d.BytesSeen > budgets.MaxManifestBytes
}

// stop ends the walk at entry, which is over a limit.
func (d *goProjectDiscovery) stop(entry fs.DirEntry, message string) error {
	d.stoppedAt = message
	if !entry.IsDir() {
		d.FilesSkipped++
	}
	return fs.SkipAll
}
