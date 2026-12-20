package conformance

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/lousy-agents/coach/pkg/doctor"
)

// capabilitySymlinks marks a case that needs real symbolic links, which only some platforms can create.
const capabilitySymlinks = "symlinks"

// knownCapabilities is closed: a case that needs anything else fails until the runner learns to provide it.
var knownCapabilities = map[string]bool{capabilitySymlinks: true}

// caseSpec is a case's case.json.
type caseSpec struct {
	// Description says what the case shows, for the maintainer reviewing expected.json.
	Description string `json:"description"`
	// MinSpecVersion is the oldest spec_version whose library the case applies to.
	MinSpecVersion string `json:"min_spec_version"`
	// Requires names what the platform must provide to stage the case.
	Requires []string `json:"requires"`
	// EmptyTree marks a case whose tree is empty. It has no repo/ folder, because git keeps no empty folder.
	EmptyTree bool `json:"empty_tree"`
	// OutsideRoot marks a case whose links lead into an outside/ folder beside repo/, outside the scan root.
	OutsideRoot bool `json:"outside_root"`
	// Input holds the run's options.
	Input caseInput `json:"input"`
	// Files are files declared by name and content, for names git or a Go module zip cannot carry, such as an NFD
	// name or a file under vendor/.
	Files []declaredFile `json:"files"`
	// Links are the case's symbolic links. They are declared, not committed, because Go module zips and npm pack
	// drop symbolic links.
	Links []declaredLink `json:"links"`
}

// caseInput holds the Input options a case may set. Ignore inputs, Paths and overlays join it with the tasks that
// make Run accept them.
type caseInput struct {
	Limits doctor.Limits `json:"limits"`
}

// declaredFile is a file at a repo-relative Path, with Content as text or ContentBase64 as any bytes; exactly one is
// set.
type declaredFile struct {
	Path          string  `json:"path"`
	Content       *string `json:"content"`
	ContentBase64 *string `json:"content_base64"`
}

// declaredLink is a symbolic link at a repo-relative Path whose link text is Target.
type declaredLink struct {
	Path   string `json:"path"`
	Target string `json:"target"`
}

// decodeCaseSpec decodes case.json strictly: an unknown field anywhere, or more than one JSON value, is an error,
// so a misspelt option never runs as its default.
func decodeCaseSpec(raw []byte) (caseSpec, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var spec caseSpec
	if err := decoder.Decode(&spec); err != nil {
		return caseSpec{}, fmt.Errorf("case.json: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return caseSpec{}, errors.New("case.json holds more than one JSON value")
	}
	if err := checkCaseSpecText(raw); err != nil {
		return caseSpec{}, err
	}
	return spec, validateCaseSpec(spec)
}

func validateCaseSpec(spec caseSpec) error {
	if spec.Description == "" {
		return errors.New("case.json has no description")
	}
	if _, err := parseSpecVersion(spec.MinSpecVersion); err != nil {
		return fmt.Errorf("case.json's min_spec_version %q is not a version: %w", spec.MinSpecVersion, err)
	}
	return validateCapabilities(spec)
}

func validateCapabilities(spec caseSpec) error {
	seen := map[string]bool{}
	for _, capability := range spec.Requires {
		if !knownCapabilities[capability] {
			return fmt.Errorf("case.json requires unknown capability %q", capability)
		}
		if seen[capability] {
			return fmt.Errorf("case.json requires %q twice", capability)
		}
		seen[capability] = true
	}
	switch {
	case len(spec.Links) > 0 && !seen[capabilitySymlinks]:
		return fmt.Errorf("case.json declares links but does not require %q", capabilitySymlinks)
	case len(spec.Links) == 0 && seen[capabilitySymlinks]:
		return fmt.Errorf("case.json requires %q but declares no links", capabilitySymlinks)
	}
	return nil
}

func (spec caseSpec) needsSymlinks() bool {
	return len(spec.Links) > 0
}
