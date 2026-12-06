package tstoolchain

import (
	"encoding/json"
	"strings"
)

// exportTargets are the strings an exports entry names: the entry itself, or the node, import and default conditions of it,
// which are the ones the analyzer picks among.
func exportTargets(raw json.RawMessage) []string {
	var single string
	if json.Unmarshal(raw, &single) == nil {
		return []string{single}
	}
	var conditions map[string]json.RawMessage
	if json.Unmarshal(raw, &conditions) != nil {
		return nil
	}
	var targets []string
	for _, condition := range []string{"node", "import", "default"} {
		var target string
		if json.Unmarshal(conditions[condition], &target) == nil && conditions[condition] != nil {
			targets = append(targets, target)
		}
	}
	return targets
}

// urlIgnoredCharacters are the characters a URL parser drops from a target, so a segment spelled with one of them in it is read
// as the segment without it.
var urlIgnoredCharacters = strings.NewReplacer("\t", "", "\n", "", "\r", "")

// isPackageTarget is Node's rule for the target of an exports entry: it starts with "./", and no segment after that is empty,
// ".", ".." or "node_modules", so it can only name a file under the package. An encoded segment is not decoded, so it is refused.
func isPackageTarget(target string) bool {
	target = urlIgnoredCharacters.Replace(target)
	if !strings.HasPrefix(target, "./") || strings.Contains(target, "%") {
		return false
	}
	for _, segment := range strings.Split(strings.ReplaceAll(target[2:], `\`, "/"), "/") {
		if segment == "" || segment == "." || segment == ".." || strings.EqualFold(segment, "node_modules") {
			return false
		}
	}
	return true
}
