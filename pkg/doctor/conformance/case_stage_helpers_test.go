package conformance

import (
	"context"
	"fmt"
	"io/fs"

	"github.com/lousy-agents/coach/pkg/doctor"
)

// caseStage is one way of handing a case's tree to the library.
type caseStage struct {
	name       string
	needsLinks bool
	open       stageOpener
}

var mapFSStage = caseStage{name: stageNameMapFS, open: openMapFSStage}

var osfsStage = caseStage{name: stageNameOSFS, needsLinks: true, open: openOSFSStage}

func openMapFSStage(c loadedCase, _ runnerOptions) (fs.FS, func() error, error) {
	return stageMapFS(c), func() error { return nil }, nil
}

func openOSFSStage(c loadedCase, options runnerOptions) (fs.FS, func() error, error) {
	fsys, err := stageOSFSTree(c, options.tempDir())
	if err != nil {
		return nil, nil, err
	}
	return fsys, fsys.Close, nil
}

// stagesFor lists the stages a case runs in: every case in fstest.MapFS, and a case with links also on a real
// folder, because only real links show what osfs and os.Root make of them.
func stagesFor(c loadedCase) []caseStage {
	if c.spec.needsSymlinks() {
		return []caseStage{mapFSStage, osfsStage}
	}
	return []caseStage{mapFSStage}
}

// stageReport runs the library on the case staged one way and returns the report as the runner encodes it.
func stageReport(c loadedCase, stage caseStage, options runnerOptions) ([]byte, error) {
	fsys, closeStage, err := options.opener(stage)(c, options)
	if err != nil {
		return nil, fmt.Errorf("case %q (%s): staging failed: %w", c.name, stage.name, err)
	}
	defer closeStage()
	if err := checkStagedLinks(fsys, c.spec.Links); err != nil {
		return nil, fmt.Errorf("case %q (%s): %w", c.name, stage.name, err)
	}
	report, err := doctor.Run(context.Background(), doctor.Input{FS: fsys, Limits: c.spec.Input.Limits})
	if err != nil {
		return nil, fmt.Errorf("case %q (%s): doctor.Run failed: %w", c.name, stage.name, err)
	}
	if err := checkSpecVersion(c, report.SpecVersion); err != nil {
		return nil, err
	}
	return encodeReport(report)
}

// checkSpecVersion fails a case written for a newer spec than the library reports. The cases and the library change
// in the same commit here, so such a case is a mistake, not a case to skip.
func checkSpecVersion(c loadedCase, reported string) error {
	library, err := parseSpecVersion(reported)
	if err != nil {
		return fmt.Errorf("case %q: the library reports spec_version %q, which is not a version", c.name, reported)
	}
	if specVersionBefore(library, c.minSpecVersion) {
		return fmt.Errorf("case %q needs spec_version %s or later, and the library reports %s", c.name, c.spec.MinSpecVersion, reported)
	}
	return nil
}
