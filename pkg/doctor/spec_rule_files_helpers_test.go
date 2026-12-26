package doctor_test

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/gomega"
)

// rulesReading returns the short names of the built-in rules that read a file at path, by what each rule's entry in
// criteria.json says, sorted. A presence rule reads no file.
func rulesReading(spec doctor.SpecData, path string) []string {
	names := []string{}
	for _, criterion := range spec.Criteria {
		if readsFile(spec, criterion, path) {
			names = append(names, strings.TrimPrefix(criterion.ID, "doctor/"))
		}
	}
	return sorted(names)
}

func readsFile(spec doctor.SpecData, criterion doctor.SpecCriterion, path string) bool {
	var args struct {
		InstructionFormats []string `json:"instruction_formats"`
		Key                string   `json:"key"`
		Commands           string   `json:"commands"`
		Skills             string   `json:"skills"`
	}
	Expect(json.Unmarshal(criterion.CheckArgs, &args)).To(Succeed())
	isRule := strings.Contains("/"+path, "/.claude/rules/")
	switch criterion.CheckMethod {
	case "inventory.brokenReference":
		return slices.Contains(args.InstructionFormats, doctor.InstructionFormatOf(path))
	case "inventory.frontmatterKey":
		return isRule && args.Key == "paths" || doctor.InstructionFormatOf(path) == "copilot-scoped" && args.Key == "applyTo"
	case "inventory.edgePresent", "inventory.externalImport":
		name := path[strings.LastIndex(path, "/")+1:]
		return isRule || slices.Contains([]string{"CLAUDE.md", "CLAUDE.local.md", "AGENTS.md"}, name)
	case "inventory.brokenMention":
		_, skill, isInSkills := strings.Cut("/"+path, "/"+args.Skills+"/")
		return strings.HasPrefix(path, args.Commands+"/") || isInSkills && strings.HasSuffix(skill, "/SKILL.md") && strings.Count(skill, "/") == 1
	}
	return false
}
