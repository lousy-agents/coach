package noshow

import (
	"encoding/json"
	"slices"
)

// checkArgs is a criterion's check_args, decoded for its method: the one field its method uses is set.
type checkArgs struct {
	fileExists      *fileExistsArgs
	edgePresent     *edgePresentArgs
	externalImport  *externalImportArgs
	brokenReference *brokenReferenceArgs
	brokenMention   *brokenMentionArgs
	frontmatterKey  *frontmatterKeyArgs
	danglingLink    *danglingLinkArgs
}

// checkArgDecoders decodes and checks the check_args of each check method this version of the library runs.
var checkArgDecoders = map[string]func(json.RawMessage, specData) (checkArgs, error){
	"inventory.fileExists":     decodeFileExistsArgs,
	"inventory.edgePresent":    decodeEdgePresentArgs,
	"inventory.externalImport": decodeExternalImportArgs,
	brokenReferenceMethod:      decodeBrokenReferenceArgs,
	"inventory.brokenMention":  decodeBrokenMentionArgs,
	frontmatterKeyMethod:       decodeFrontmatterKeyArgs,
	danglingLinkMethod:         decodeDanglingLinkArgs,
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
func decodeArgs[T any](raw json.RawMessage, validate func(T) error) (*T, error) {
	var args T
	if err := decodeStrictValue(raw, &args); err != nil {
		return nil, err
	}
	if err := validate(args); err != nil {
		return nil, err
	}
	return &args, nil
}

func decodeFileExistsArgs(raw json.RawMessage, data specData) (checkArgs, error) {
	args, err := decodeArgs(raw, func(args fileExistsArgs) error {
		return firstUnmet(
			requireHarness("harness", args.Harness, data),
			require(len(args.Paths) > 0, "paths is required"),
			require(!slices.ContainsFunc(args.Paths, isNotRepoPathOrDirectory),
				"paths holds a value that is not a repo path"),
		)
	})
	return checkArgs{fileExists: args}, err
}

func decodeEdgePresentArgs(raw json.RawMessage, data specData) (checkArgs, error) {
	args, err := decodeArgs(raw, func(args edgePresentArgs) error {
		return firstUnmet(
			requireHarness("from_harness", args.FromHarness, data),
			require(edgeTypeValues[args.EdgeType],
				"edge_type %q is not hard-import, soft-reference or glob-binding", args.EdgeType),
			require(len(args.MalformedReasons) > 0, "malformed_reasons is required"),
			require(!slices.ContainsFunc(args.MalformedReasons, isNotMalformedReason),
				"malformed_reasons holds a reason this version of the library does not report"),
		)
	})
	return checkArgs{edgePresent: args}, err
}

func decodeExternalImportArgs(raw json.RawMessage, data specData) (checkArgs, error) {
	args, err := decodeArgs(raw, func(args externalImportArgs) error {
		return firstUnmet(requireHarness("from_harness", args.FromHarness, data))
	})
	return checkArgs{externalImport: args}, err
}

// brokenMentionArgs: the rule finds each @ mention in a harness's own commands and skills that leads to nothing.
type brokenMentionArgs struct {
	Harness string `json:"harness"`
	mentionFolders
}

func decodeBrokenMentionArgs(raw json.RawMessage, data specData) (checkArgs, error) {
	args, err := decodeArgs(raw, func(args brokenMentionArgs) error {
		return firstUnmet(
			requireHarness("harness", args.Harness, data),
			require(isRepoPath(args.Commands), "commands must be a folder's repo path"),
			require(isRepoPath(args.Skills), "skills must be a folder's repo path"),
			require(folderOf(args.Commands) == folderOf(args.Skills), "commands and skills must lie in one folder"),
		)
	})
	return checkArgs{brokenMention: args}, err
}

func isNotMalformedReason(reason string) bool { return !malformedReasonValues[reason] }

func requireHarness(field, name string, data specData) requirement {
	return require(data.hasHarness(name), "%s %q is not a harness in harnesses.json", field, name)
}
