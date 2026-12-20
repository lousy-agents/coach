package doctor

import (
	"encoding/json"
	"slices"
)

// checkArgDecoders decodes and checks the check_args of each check method this version of the library runs.
var checkArgDecoders = map[string]func(json.RawMessage, specData) (any, error){
	"inventory.fileExists":     decodeFileExistsArgs,
	"inventory.edgePresent":    decodeEdgePresentArgs,
	"inventory.externalImport": decodeExternalImportArgs,
}

// fileExistsArgs: the rule finds nothing when a file in the tree is one of Paths or lies below one.
type fileExistsArgs struct {
	Harness string   `json:"harness"`
	Paths   []string `json:"paths"`
	// MatchBasename lets a path with no "/" also match a file of that name at any depth.
	MatchBasename bool `json:"match_basename"`
}

// edgePresentArgs: the rule finds each malformed edge of EdgeType from a file of FromHarness whose reason is one of
// MalformedReasons, wherever the edge points. Both lists are required, so leaving one out cannot widen a rule.
type edgePresentArgs struct {
	FromHarness      string   `json:"from_harness"`
	EdgeType         string   `json:"edge_type"`
	MalformedReasons []string `json:"malformed_reasons"`
}

// externalImportArgs: the rule finds each Claude @import in a file of FromHarness that resolves outside the tree.
type externalImportArgs struct {
	FromHarness string `json:"from_harness"`
}

// decodeArgs decodes raw strictly into T, then checks it with validate.
func decodeArgs[T any](raw json.RawMessage, validate func(T) error) (any, error) {
	var args T
	if err := decodeStrictValue(raw, &args); err != nil {
		return nil, err
	}
	if err := validate(args); err != nil {
		return nil, err
	}
	return args, nil
}

func decodeFileExistsArgs(raw json.RawMessage, data specData) (any, error) {
	return decodeArgs(raw, func(args fileExistsArgs) error {
		return firstUnmet(
			requireHarness("harness", args.Harness, data),
			require(len(args.Paths) > 0, "paths is required"),
			require(!slices.ContainsFunc(args.Paths, isNotRepoPathOrDirectory),
				"paths holds a value that is not a repo path"),
		)
	})
}

func decodeEdgePresentArgs(raw json.RawMessage, data specData) (any, error) {
	return decodeArgs(raw, func(args edgePresentArgs) error {
		return firstUnmet(
			requireHarness("from_harness", args.FromHarness, data),
			require(edgeTypeValues[args.EdgeType],
				"edge_type %q is not hard-import, soft-reference or glob-binding", args.EdgeType),
			require(len(args.MalformedReasons) > 0, "malformed_reasons is required"),
			require(!slices.ContainsFunc(args.MalformedReasons, isNotMalformedReason),
				"malformed_reasons holds a reason this version of the library does not report"),
		)
	})
}

func decodeExternalImportArgs(raw json.RawMessage, data specData) (any, error) {
	return decodeArgs(raw, func(args externalImportArgs) error {
		return firstUnmet(requireHarness("from_harness", args.FromHarness, data))
	})
}

func isNotMalformedReason(reason string) bool { return !malformedReasonValues[reason] }

func requireHarness(field, name string, data specData) requirement {
	return require(data.hasHarness(name), "%s %q is not a harness in harnesses.json", field, name)
}
