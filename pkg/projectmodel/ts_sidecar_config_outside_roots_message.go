package projectmodel

import (
	"fmt"
	"path"
	"strconv"
	"strings"
)

func tsConfigOutsideRootsMessage(roots, outside []string) string {
	where := fmt.Sprintf("no tsconfig.json was discovered under the policy's roots (%s)", strings.Join(roots, ", "))
	directories := make([]string, len(outside))
	for i, config := range outside {
		directories[i] = path.Dir(config)
	}
	remedy := "or put a tsconfig.json under a root"
	if len(outside) == 1 {
		return fmt.Sprintf("%s, but a tsconfig.json exists outside them (%s): add its directory (%s) to the roots, %s", where, outside[0], listed(directories, true), remedy)
	}
	return fmt.Sprintf("%s, but tsconfig.json files exist outside them (%s): add their directories (%s) to the roots, %s", where, listed(outside, false), listed(directories, true), remedy)
}

// listed is the first few items, quoted or not, and how many more there are.
func listed(items []string, quoted bool) string {
	shown := items[:min(len(items), namedTSConfigLimit)]
	names := make([]string, len(shown))
	for i, item := range shown {
		names[i] = item
		if quoted {
			names[i] = strconv.Quote(item)
		}
	}
	text := strings.Join(names, ", ")
	if more := len(items) - len(shown); more > 0 {
		text += fmt.Sprintf(" and %d more", more)
	}
	return text
}
