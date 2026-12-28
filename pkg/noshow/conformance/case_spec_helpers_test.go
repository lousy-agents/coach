package conformance

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"

	"github.com/lousy-agents/coach/pkg/noshow"
)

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
	// HideLinkFacts hands every stage an FS without fs.ReadLinkFS, as a file system without symbolic links is
	// (AC-3.4). Declared links are still created and checked before the stage hides them.
	HideLinkFacts bool `json:"hide_link_facts"`
	// Links are the case's symbolic links. They are declared, not committed, because Go module zips and npm pack
	// drop symbolic links.
	Links []declaredLink `json:"links"`
}

// caseInput holds the Input options a case may set. A caller's ignore matcher is Go code, which a case cannot hold, so Go
// specs cover it.
type caseInput struct {
	Limits    noshow.Limits `json:"limits"`
	ListFiles bool          `json:"list_files"`
	Ignore    caseIgnore    `json:"ignore"`
	// Paths limits the run to some files. An absent field is a run over the whole tree.
	Paths []string `json:"paths"`
	// Overlay lays edits over the staged tree that no stage writes to it.
	Overlay *caseOverlay `json:"overlay"`
}

// caseOverlay holds what noshow.Overlay gets: the new text of files by path, and the paths to delete.
type caseOverlay struct {
	Contents map[string]string `json:"contents"`
	Deleted  []string          `json:"deleted"`
}

// over returns fsys with the edits laid over it, or fsys itself where the case has none.
func (o *caseOverlay) over(fsys fs.FS) (fs.FS, error) {
	if o == nil {
		return fsys, nil
	}
	contents := make(map[string][]byte, len(o.Contents))
	for path, text := range o.Contents {
		contents[path] = []byte(text)
	}
	return noshow.Overlay(fsys, contents, o.Deleted)
}

// caseIgnore holds the ignore options a case may set. An absent exclude field passes nil, which is not given; an
// empty string passes an empty, non-nil slice, which is.
type caseIgnore struct {
	Disable        bool    `json:"disable"`
	InfoExclude    *string `json:"info_exclude"`
	GlobalExcludes *string `json:"global_excludes"`
}

func (c caseIgnore) input() noshow.IgnoreInput {
	return noshow.IgnoreInput{Disable: c.Disable, InfoExclude: givenBytes(c.InfoExclude), GlobalExcludes: givenBytes(c.GlobalExcludes)}
}

func givenBytes(text *string) []byte {
	if text == nil {
		return nil
	}
	return []byte(*text)
}

// declaredFile is a file at a repo-relative Path, with Content as text or ContentBase64 as any bytes; exactly one is
// set. After decoding, Path holds the name's bytes whichever way it was declared.
type declaredFile struct {
	Path string `json:"path"`
	// PathBase64 declares, instead of Path, a name that is not UTF-8, which JSON text cannot hold.
	PathBase64    *string `json:"path_base64"`
	Content       *string `json:"content"`
	ContentBase64 *string `json:"content_base64"`
}

// declaredLink is a symbolic link at a repo-relative Path whose link text is Target. After decoding, Path holds the
// name's bytes whichever way it was declared.
type declaredLink struct {
	Path       string  `json:"path"`
	PathBase64 *string `json:"path_base64"`
	Target     string  `json:"target"`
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
	resolved, err := resolveDeclaredNames(spec)
	if err != nil {
		return caseSpec{}, err
	}
	return resolved, validateCaseSpec(resolved)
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
