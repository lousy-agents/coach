package doctor

import (
	"fmt"
	"slices"
	"strings"
)

type assumptionsFile struct {
	Assumptions []HarnessAssumption `json:"assumptions"`
}

func decodeAssumptionsFile(name string, body []byte, data specData) (specData, error) {
	var file assumptionsFile
	if err := decodeStrict(name, body, &file); err != nil {
		return data, err
	}
	err := firstError(
		func() error {
			return eachUnmet("assumptions", file.Assumptions, func(each HarnessAssumption) error { return validateAssumption(each, data) })
		},
		func() error { return requireUnique("assumption id", file.Assumptions, assumptionID) },
		func() error { return requireNoticedAssumptions(file.Assumptions) },
	)
	if err != nil {
		return data, fmt.Errorf("%s: %w", name, err)
	}
	data.Assumptions = file.Assumptions
	return data, nil
}

func assumptionID(each HarnessAssumption) string { return each.ID }

func validateAssumption(each HarnessAssumption, data specData) error {
	return firstUnmet(
		require(isSnakeName(each.ID), "id %q is not a snake_case name", each.ID),
		require(data.hasHarness(each.Harness), "%s: harness %q is not a harness in harnesses.json", each.ID, each.Harness),
		require(!isBlank(each.Text), "%s: text is required", each.ID),
		require(!isBlank(each.Version), "%s: version is required", each.ID),
		require(isCalendarDate(each.Checked), "%s: checked %q is not a YYYY-MM-DD date", each.ID, each.Checked),
		require(isHTTPSURL(each.Source), "%s: source %q is not an https URL with a host", each.ID, each.Source),
	)
}

func isSnakeName(name string) bool { return isKebabName(strings.ReplaceAll(name, "_", "-")) }

// requireNoticedAssumptions fails unless assumptions is in the order of its ids and holds each that a notice can name.
func requireNoticedAssumptions(assumptions []HarnessAssumption) error {
	ids := make([]string, len(assumptions))
	for i, each := range assumptions {
		ids[i] = each.ID
	}
	return firstUnmet(
		require(slices.IsSorted(ids), "assumptions are not in the order of their ids"),
		require(slices.Contains(ids, assumeSettingsAccepted), "assumption %q is missing", assumeSettingsAccepted),
		require(slices.Contains(ids, assumeExcludesFolder), "assumption %q is missing", assumeExcludesFolder),
		require(slices.Contains(ids, assumeRuleOrder), "assumption %q is missing", assumeRuleOrder),
	)
}
