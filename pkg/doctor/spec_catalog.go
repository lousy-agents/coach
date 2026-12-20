package doctor

import (
	"fmt"
	"slices"
)

// locationCatalog names where agent files live. docs/doctor/spec.md defines how a path matches a location.
type locationCatalog struct {
	Locations []catalogLocation `json:"locations"`
	// NestedInstructionFiles are file names that are instructions in any directory, not only at the root.
	NestedInstructionFiles []nestedInstructionFile `json:"nested_instruction_files"`
}

type catalogLocation struct {
	ID                  string   `json:"id"`
	Path                string   `json:"path"`
	Match               string   `json:"match"`
	PrimaryConstruct    string   `json:"primary_construct"`
	SecondaryConstructs []string `json:"secondary_constructs"`
	HarnessHints        []string `json:"harness_hints"`
	InstructionFormat   string   `json:"instruction_format"`
	// IncludeSubdirectories and FileSuffix apply only to a directory-prefix location; an exact one refuses them.
	IncludeSubdirectories *bool  `json:"include_subdirectories"`
	FileSuffix            string `json:"file_suffix"`
}

type nestedInstructionFile struct {
	Name              string `json:"name"`
	InstructionFormat string `json:"instruction_format"`
}

func decodeCatalogFile(name string, body []byte, data specData) (specData, error) {
	var catalog locationCatalog
	if err := decodeStrict(name, body, &catalog); err != nil {
		return data, err
	}
	if err := validateCatalog(catalog, data); err != nil {
		return data, fmt.Errorf("%s: %w", name, err)
	}
	catalog.Locations = slices.Clip(catalog.Locations)
	catalog.NestedInstructionFiles = slices.Clip(catalog.NestedInstructionFiles)
	data.Catalog = catalog
	return data, nil
}

func validateCatalog(catalog locationCatalog, data specData) error {
	checkLocation := func(location catalogLocation) error { return validateCatalogLocation(location, data) }
	return firstError(
		func() error {
			return firstUnmet(
				require(len(catalog.Locations) > 0, "locations is required"),
				require(len(catalog.NestedInstructionFiles) > 0, "nested_instruction_files is required"),
			)
		},
		func() error { return eachUnmet("locations", catalog.Locations, checkLocation) },
		func() error { return requireUnique("location id", catalog.Locations, locationID) },
		func() error {
			return eachUnmet("nested_instruction_files", catalog.NestedInstructionFiles, validateNestedInstructionFile)
		},
		func() error {
			return requireUnique("nested_instruction_files name", catalog.NestedInstructionFiles, nestedFileName)
		},
	)
}

func locationID(location catalogLocation) string { return location.ID }

func nestedFileName(file nestedInstructionFile) string { return file.Name }

func validateNestedInstructionFile(file nestedInstructionFile) error {
	return firstUnmet(
		require(isPathSegment(file.Name), "nested_instruction_files: %q is not one file name", file.Name),
		require(instructionFormatValues[file.InstructionFormat],
			"nested_instruction_files: instruction_format %q is not a known format", file.InstructionFormat),
	)
}
