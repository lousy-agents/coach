package conformance

import (
	"bytes"
	"os"
	"path"
)

// writeProposal makes the case's folder in root and writes its reports there. It fails rather than reuse anything
// already at either name.
func writeProposal(root *os.Root, name string, reports map[string][]byte) error {
	if err := root.Mkdir(name, 0o755); err != nil {
		return err
	}
	mapFSReport := reports[stageNameMapFS]
	if err := writeNewFile(root, path.Join(name, proposedReportFile), mapFSReport); err != nil {
		return err
	}
	osfsReport, ran := reports[stageNameOSFS]
	if !ran || bytes.Equal(osfsReport, mapFSReport) {
		return nil
	}
	return writeNewFile(root, path.Join(name, proposedOSFSReportFile), osfsReport)
}
