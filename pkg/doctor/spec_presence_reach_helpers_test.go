package doctor_test

import (
	"encoding/json"
	"path"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/gomega"
)

type presenceArgs struct {
	Harness       string   `json:"harness"`
	Paths         []string `json:"paths"`
	MatchBasename bool     `json:"match_basename"`
}

// unreachablePresenceRules lists the inventory.fileExists rules that no file can trigger: no probe file belongs to
// the rule's harness without satisfying one of the rule's paths, so the harness is in use only through files the
// rule accepts. Probes stand for every route spec.md gives a harness: each indicator, a nested instruction name, and
// a subdirectory's Claude rules file.
func unreachablePresenceRules(spec doctor.SpecData) []string {
	var unreachable []string
	probes := ownershipProbes(spec)
	for _, criterion := range spec.Criteria {
		if criterion.CheckMethod != presenceMethod {
			continue
		}
		var args presenceArgs
		Expect(json.Unmarshal(criterion.CheckArgs, &args)).To(Succeed())
		if !slices.ContainsFunc(probes, func(file string) bool {
			return specOwner(spec, file) == criterion.AppliesToHarness && !satisfiesAnyPath(file, args)
		}) {
			unreachable = append(unreachable, criterion.ID)
		}
	}
	return unreachable
}

func satisfiesAnyPath(file string, args presenceArgs) bool {
	return slices.ContainsFunc(args.Paths, func(p string) bool { return pathSatisfies(file, p, args.MatchBasename) })
}

// pathSatisfies mirrors inventory.fileExists: the file is the path, lies below it, or, with match_basename and a
// path with no "/", has that name.
func pathSatisfies(file, p string, matchBasename bool) bool {
	below := strings.HasPrefix(file, strings.TrimSuffix(p, "/")+"/")
	byName := matchBasename && !strings.Contains(p, "/") && path.Base(file) == p
	return file == p || below || byName
}
