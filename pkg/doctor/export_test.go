package doctor

// These names exist only in tests, so the acceptance specs can reach the spec data without widening the public API.
var (
	SpecFiles        = specFiles
	BuiltinSpec      = builtinSpec
	ParseSpecVersion = parseSpecVersion
)

type SpecData = specData

// LoadSpec decodes the spec files under spec/ in a tree a spec builds.
var LoadSpec = loadSpec

// DecodeStrict decodes body as the spec decoder does, refusing unknown fields, repeated or non-snake_case keys and
// trailing data.
var DecodeStrict = decodeStrict

// SpecFileNames lists the files under spec/ the decoder reads.
func SpecFileNames() []string {
	names := make([]string, 0, len(specFileOrder))
	for _, file := range specFileOrder {
		names = append(names, file.name)
	}
	return names
}

type (
	SpecCriterion = criterion
	SpecHarness   = harnessFootprint
	SpecLocation  = catalogLocation
)
