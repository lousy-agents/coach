package conformance

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	proposedReportFile     = "report.json"
	proposedOSFSReportFile = "report-osfs.json"
)

// proposeReports writes the library's current report for every case under casesRoot to outDir/<case>/report.json,
// for the maintainer to review before copying it into expected.json by hand. When a case's osfs stage reports
// differently, that report goes beside it as report-osfs.json. outDir must be absolute, outside the cases folder and
// empty, and every write goes through it as an os.Root without replacing or following anything already there, so
// no link planted in it can redirect a write. A case that cannot run is named in the error; the others are written.
func proposeReports(casesRoot, outDir string, options runnerOptions) error {
	if !filepath.IsAbs(outDir) {
		return fmt.Errorf("the scratch folder %q must be an absolute path", outDir)
	}
	if err := refuseInsideCases(casesRoot, outDir); err != nil {
		return err
	}
	names, err := caseNames(casesRoot)
	if err != nil {
		return err
	}
	root, err := openEmptyScratch(outDir)
	if err != nil {
		return err
	}
	defer root.Close()
	var failures []error
	for _, name := range names {
		failures = append(failures, proposeCase(casePath(casesRoot, name), root, options))
	}
	return errors.Join(failures...)
}

func proposeCase(caseDir string, root *os.Root, options runnerOptions) error {
	loaded, err := loadCase(caseDir)
	if err != nil {
		return err
	}
	reports := map[string][]byte{}
	for _, stage := range stagesFor(loaded) {
		if availability(loaded, stage, options) != stageAvailable {
			continue
		}
		if reports[stage.name], err = stageReport(loaded, stage, options); err != nil {
			return err
		}
	}
	return writeProposal(root, loaded.name, reports)
}
