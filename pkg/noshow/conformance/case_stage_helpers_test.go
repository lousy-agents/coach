package conformance

import (
	"context"
	"fmt"
	"io/fs"

	"github.com/lousy-agents/coach/pkg/noshow"
)

// caseStage is one way of handing a case's tree to the library.
type caseStage struct {
	name   string
	onDisk bool
	open   stageOpener
}

var mapFSStage = caseStage{name: stageNameMapFS, open: openMapFSStage}

var osfsStage = caseStage{name: stageNameOSFS, onDisk: true, open: openOSFSStage}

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

// stagesFor lists the stages a case runs in: every case in fstest.MapFS, and a case with links or with names that are
// not UTF-8 also on a real folder, because only a real file system shows what osfs and os.Root make of them.
func stagesFor(c loadedCase) []caseStage {
	if c.spec.needsSymlinks() || c.spec.needsNonUTF8Names() || c.spec.needsPOSIXNames() {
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
	if c.spec.HideLinkFacts {
		fsys = linklessFS{fsys}
	}
	edited, err := c.spec.Input.Overlay.over(fsys)
	if err != nil {
		return nil, fmt.Errorf("case %q (%s): noshow.Overlay failed: %w", c.name, stage.name, err)
	}
	input := noshow.Input{
		FS: edited, Paths: c.spec.Input.Paths,
		Limits: c.spec.Input.Limits, ListFiles: c.spec.Input.ListFiles, Ignore: c.spec.Input.Ignore.input(),
	}
	report, err := noshow.Run(context.Background(), input)
	if err != nil {
		return nil, fmt.Errorf("case %q (%s): noshow.Run failed: %w", c.name, stage.name, err)
	}
	if err := checkSpecVersion(c, report.SpecVersion); err != nil {
		return nil, err
	}
	return encodeReport(report)
}

// stageAvailability says whether this platform can run a stage of a case: it can, it lacks symbolic links, which
// makes the run not conformant, or its file system cannot hold a name the case declares, which no harness on it can
// meet either.
type stageAvailability int

const (
	stageAvailable stageAvailability = iota
	stageSkipped
	stageUnsupported
)

func availability(c loadedCase, stage caseStage, options runnerOptions) stageAvailability {
	switch {
	case !stage.onDisk:
		return stageAvailable
	case c.spec.needsSymlinks() && !options.linksSupported:
		return stageSkipped
	case c.spec.needsNonUTF8Names() && !options.nonUTF8Names:
		return stageUnsupported
	case c.spec.needsPOSIXNames() && !options.posixNames:
		return stageUnsupported
	}
	return stageAvailable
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

// linklessFS shows a stage's tree through fs.FS and fs.ReadDirFS only, so the library cannot read its links. Its
// listing still names each link as one, as a file system without link support lists a link it holds.
type linklessFS struct{ fsys fs.FS }

func (l linklessFS) Open(name string) (fs.File, error)          { return l.fsys.Open(name) }
func (l linklessFS) ReadDir(name string) ([]fs.DirEntry, error) { return fs.ReadDir(l.fsys, name) }
