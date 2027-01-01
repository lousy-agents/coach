package conformance

import (
	"fmt"
	"os"
	"path/filepath"
)

func readCaseSpec(dir, name string, present map[string]bool) (caseSpec, error) {
	if !present[caseFile] {
		return caseSpec{}, fmt.Errorf("case %q has no case.json", name)
	}
	raw, err := os.ReadFile(filepath.Join(dir, caseFile))
	if err != nil {
		return caseSpec{}, fmt.Errorf("case %q: %w", name, err)
	}
	spec, err := decodeCaseSpec(raw)
	if err != nil {
		return caseSpec{}, fmt.Errorf("case %q: %w", name, err)
	}
	return spec, nil
}
