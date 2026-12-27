package doctor

import (
	"encoding/json"
	"slices"
)

const frontmatterKeyMethod = "inventory.frontmatterKey"

// frontmatterKeyArgs: the rule finds each file that Harness loads and whose frontmatter writes Key with one of Problems.
type frontmatterKeyArgs struct {
	Harness  string   `json:"harness"`
	Key      string   `json:"key"`
	Problems []string `json:"problems"`
}

// areAboutPatterns reports whether the rule looks at single patterns, of which one file can have many.
func (a frontmatterKeyArgs) areAboutPatterns() bool {
	return slices.ContainsFunc(a.Problems, func(problem string) bool { return isPatternStatus[keyStatus(problem)] })
}

// frontmatterKeyHarnesses names the harness that reads each key.
var frontmatterKeyHarnesses = map[string]string{rulePathsKey: "claude", applyToKey: "copilot"}

func decodeFrontmatterKeyArgs(raw json.RawMessage, data specData) (checkArgs, error) {
	args, err := decodeArgs(raw, func(args frontmatterKeyArgs) error {
		return firstUnmet(
			requireHarness("harness", args.Harness, data),
			require(keyStatusValues[args.Key] != nil, "key %q is not one this version of the library reads", args.Key),
			require(frontmatterKeyHarnesses[args.Key] == args.Harness, "harness %q does not read key %q", args.Harness, args.Key),
			require(len(args.Problems) > 0, "problems is required"),
			require(!slices.ContainsFunc(args.Problems, func(problem string) bool { return !keyStatusValues[args.Key][keyStatus(problem)] }),
				"problems holds one this version of the library does not report for key %q", args.Key),
		)
	})
	return checkArgs{frontmatterKey: args}, err
}
