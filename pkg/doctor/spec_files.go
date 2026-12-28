package doctor

import (
	"embed"
	"fmt"
	"io/fs"
	"slices"
	"sync"
)

// specFiles holds the spec data. The all: prefix keeps names that start with "." or "_", which a plain pattern drops
// (AC-8.8).
//
//go:embed all:spec
var specFiles embed.FS

const specRoot = "spec"

// specData is the decoded spec: the location catalog, harness footprints, walk skips, limits and the built-in rules.
// Every run shares one value, so nothing changes it after decoding.
type specData struct {
	Version      string
	Harnesses    []harnessFootprint
	Catalog      locationCatalog
	Skips        walkSkips
	Limits       specLimits
	CheckMethods []checkMethod
	Assumptions  []HarnessAssumption
	Criteria     []criterion
	// claimable is worked out from the harnesses and the catalog once they are decoded.
	claimable claimablePaths
}

// specFile decodes one file of the spec and returns data with that file's part filled in. Files decode in order, so
// each can be checked against those before it.
type specFile struct {
	name   string
	decode func(name string, body []byte, data specData) (specData, error)
}

// specFileOrder lists every spec file in decoding order: criteria refer to harnesses and check methods, and the
// catalog and the assumptions to harnesses.
var specFileOrder = []specFile{
	{"version.json", decodeVersionFile},
	{"harnesses.json", decodeHarnessesFile},
	{"assumptions.json", decodeAssumptionsFile},
	{"catalog.json", decodeCatalogFile},
	{"skips.json", decodeSkipsFile},
	{"limits.json", decodeLimitsFile},
	{"check-methods.json", decodeCheckMethodsFile},
	{"criteria.json", decodeCriteriaFile},
}

// builtinSpec decodes the embedded spec on first use and returns the same value to every later caller, so no run
// pays for decoding and importing the package costs nothing (DR-23).
var builtinSpec = sync.OnceValues(func() (*specData, error) {
	spec, err := loadSpec(specFiles)
	return &spec, err
})

// mustBuiltinSpec returns the embedded spec. The embedded files are fixed at build time and a test decodes them, so
// a failure here is a defect in the library, not in the caller's input. The value shares its slices with every other
// run, so callers read it and never change it.
func mustBuiltinSpec() specData {
	spec, err := builtinSpec()
	if err != nil {
		panic(fmt.Sprintf("doctor: the embedded spec data is invalid: %v", err))
	}
	return *spec
}

// loadSpec decodes the spec files under spec/ in fsys and checks them against each other. It reads only the files
// specFileOrder names and ignores anything else there, such as an editor's swap file in a local build; a test fails
// on such a file, so none is embedded unnoticed.
func loadSpec(fsys fs.FS) (specData, error) {
	var data specData
	for _, file := range specFileOrder {
		var err error
		if data, err = decodeSpecFile(fsys, file, data); err != nil {
			return specData{}, err
		}
	}
	data = clipSpec(data)
	data.claimable = newClaimablePaths(data)
	return data, validateCheckMethodsUsed(data)
}

// clipSpec drops the spare capacity decoding leaves on the top-level lists, so an append to one makes a copy and
// cannot write into the value every run shares.
func clipSpec(data specData) specData {
	data.Harnesses = slices.Clip(data.Harnesses)
	data.Skips.DirectoryNames = slices.Clip(data.Skips.DirectoryNames)
	data.Skips.ParentChildDirectories = slices.Clip(data.Skips.ParentChildDirectories)
	data.CheckMethods = slices.Clip(data.CheckMethods)
	data.Criteria = slices.Clip(data.Criteria)
	return data
}

func decodeSpecFile(fsys fs.FS, file specFile, data specData) (specData, error) {
	name := specRoot + "/" + file.name
	body, err := fs.ReadFile(fsys, name)
	if err != nil {
		return data, fmt.Errorf("%s: %w", name, err)
	}
	return file.decode(name, body, data)
}
