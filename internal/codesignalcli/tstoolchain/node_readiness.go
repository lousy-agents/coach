package tstoolchain

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"strconv"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/subprocess"
)

var errNodeNotFound = errors.New("node executable not found on PATH")

var errNodeVersionProbeTimedOut = errors.New("node --version timed out")

// Test seam: replaced in tests to exercise node_missing/node_unsupported/
// node_unverifiable without depending on the host's actual Node install.
var detectHostNodeMajor = func() (rawVersion string, major int, err error) {
	if _, lookErr := exec.LookPath("node"); lookErr != nil {
		return "", 0, errNodeNotFound
	}

	data, exitErr, probeErr := runNodeProbe(context.Background(), "node", "--version")
	switch {
	case errors.Is(probeErr, subprocess.ErrProbeTimedOut):
		return "", 0, errNodeVersionProbeTimedOut
	case probeErr != nil:
		return "", 0, probeErr
	case exitErr != nil:
		return "", 0, fmt.Errorf("running node --version: %w", exitErr)
	}

	rawVersion = strings.TrimSpace(string(data))
	major, err = ParseNodeMajor(rawVersion)
	return rawVersion, major, err
}

func ParseNodeMajor(rawVersion string) (int, error) {
	trimmed := strings.TrimPrefix(rawVersion, "v")
	majorPart, _, _ := strings.Cut(trimmed, ".")
	major, err := strconv.Atoi(majorPart)
	if err != nil {
		return 0, fmt.Errorf("unparsable node version %q", rawVersion)
	}
	return major, nil
}

const (
	NodeCheckKind   = "node"
	nodeCheckOrigin = "path"
)

// CheckNode is the check of the node that Coach starts, which is found outside the repository at worktreeRoot. A node that fails
// the check is told with the file of the repository that pins one, since the pin is not what was checked.
func CheckNode(worktreeRoot string) projectreadiness.Check {
	check := checkHostNode()
	if check.State == projectreadiness.Fail {
		check.Detail = joinedDetail(check.Detail, repositoryPinDetail(worktreeRoot))
	}
	return check
}

func checkHostNode() projectreadiness.Check {
	rawVersion, major, err := detectHostNodeMajor()
	if err != nil {
		if errors.Is(err, errNodeNotFound) {
			return projectreadiness.Check{State: projectreadiness.Fail, Code: projectreadiness.GapNodeMissing, Kind: NodeCheckKind, Origin: nodeCheckOrigin}
		}
		return projectreadiness.Check{State: projectreadiness.Fail, Code: projectreadiness.GapNodeUnverifiable, Kind: NodeCheckKind, Origin: nodeCheckOrigin, Detail: nodeUnverifiableDetail(err, rawVersion)}
	}
	if !NodeMajorSupported(major) {
		return projectreadiness.Check{State: projectreadiness.Fail, Code: projectreadiness.GapNodeUnsupported, Kind: NodeCheckKind, Origin: nodeCheckOrigin, Version: rawVersion}
	}
	return projectreadiness.Check{State: projectreadiness.Pass, Kind: NodeCheckKind, Origin: nodeCheckOrigin, Version: rawVersion, MiseProvided: nodeComesFromMise()}
}

func repositoryPinDetail(worktreeRoot string) string {
	file := repositoryNodePin(worktreeRoot)
	if file == "" {
		return ""
	}
	return file + " pins node, but Coach does not read it to choose the node it checks, which is the first one on PATH: put a supported node there, or choose it for your user with your version manager"
}

func joinedDetail(first, second string) string {
	if first == "" || second == "" {
		return first + second
	}
	return first + "; " + second
}

// A separate, smaller bound: maxHostNodeVersionProbeOutput (4 KiB) sizes the
// subprocess read, not the rendered diagnostic, and %q escaping can inflate
// it further.
const maxNodeUnverifiableDetailRawVersion = 200

func nodeUnverifiableDetail(err error, rawVersion string) string {
	var pathErr *fs.PathError
	switch {
	case errors.Is(err, errNodeVersionProbeTimedOut):
		return "node --version timed out"
	case rawVersion != "":
		return fmt.Sprintf("node --version printed an unparsable version: %q", truncateNodeUnverifiableRawVersion(rawVersion))
	case errors.As(err, &pathErr):
		return fmt.Sprintf("node --version failed to start: %s", truncateNodeUnverifiableRawVersion(pathErr.Err.Error()))
	default:
		return fmt.Sprintf("node --version failed: %s", err)
	}
}

func truncateNodeUnverifiableRawVersion(rawVersion string) string {
	if len(rawVersion) <= maxNodeUnverifiableDetailRawVersion {
		return rawVersion
	}
	return rawVersion[:maxNodeUnverifiableDetailRawVersion] + "...(truncated)"
}

// Kind, Origin, and Detail are deliberately never mirrored onto checks.node.
func NodeCompatibilityMirror(runtimeCheck projectreadiness.Check) projectreadiness.Check {
	return projectreadiness.Check{State: runtimeCheck.State, Code: runtimeCheck.Code, Version: runtimeCheck.Version}
}
