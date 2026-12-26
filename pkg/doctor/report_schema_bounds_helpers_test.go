package doctor_test

import (
	"reflect"
	"slices"

	"github.com/lousy-agents/coach/pkg/doctor"
)

const (
	ruleIDPattern    = `^[A-Za-z0-9][A-Za-z0-9._-]*(/[A-Za-z0-9][A-Za-z0-9._-]*)+$`
	findingIDPattern = `:[0-9]+:[0-9]+$`
	pathPattern      = `^[^/]`
)

// schemaBounds are the keywords that narrow a value beyond its type, by the place in the schema that holds them. The
// mirror reports any the schema has and this table lacks, any it lacks, and any whose value differs, so a bound
// changes only together with the library's own (AC-8.7).
func schemaBounds(specVersion string) map[string]map[string]any {
	path := map[string]any{"minLength": 1, "pattern": pathPattern}
	least := func(n int) map[string]any { return map[string]any{"minimum": n} }
	ruleID := map[string]any{"maxLength": doctor.MaxRuleIDBytes, "pattern": ruleIDPattern}
	ruleText := map[string]any{"minLength": 1, "maxLength": doctor.MaxRuleTextBytes}
	bounds := map[string]map[string]any{
		"Report": {
			"if":   map[string]any{"properties": map[string]any{"complete": map[string]any{"const": true}}},
			"then": map[string]any{"properties": map[string]any{"incomplete_causes": map[string]any{"maxItems": 0}}},
			"else": map[string]any{"properties": map[string]any{"incomplete_causes": map[string]any{"minItems": 1}}},
		},
		"Report.spec_version":                {"const": specVersion},
		"IncompleteCause.count":              least(1),
		"Scope.paths[]":                      path,
		"Finding.rule_id":                    ruleID,
		"Finding.rule_version":               least(1),
		"Finding.id":                         {"pattern": findingIDPattern},
		"Finding.fingerprint":                {"pattern": fingerprintPattern.String()},
		"Finding.path":                       path,
		"Finding.problem":                    ruleText,
		"Finding.remediation":                ruleText,
		"Finding.related_locations_left_out": least(0),
		"Range": {"dependentRequired": map[string]any{
			"start_column": []any{"end_column"}, "end_column": []any{"start_column"}}},
		"Range.start_line":             least(1),
		"Range.end_line":               least(1),
		"Range.start_column":           least(1),
		"Range.end_column":             least(1),
		"Location.path":                path,
		"RepositoryText.text":          {"maxLength": doctor.MaxRepositoryTextBytes},
		"Notice":                       {"oneOf": []any{noticeCondition(true), noticeCondition(false)}},
		"Notice.path":                  path,
		"NoticeDetail.limit":           {"enum": anyItems(noticedLimits())},
		"NoticeDetail.value":           least(1),
		"NoticeDetail.count":           least(1),
		"NoticeDetail.line":            least(1),
		"NoticeDetail.column":          least(1),
		"NoticeDetail.rule_id":         ruleID,
		"NoticeDetail.fields[]":        {"enum": anyItems(contractFields())},
		"Facts.agent_files[]":          path,
		"Facts.file_count":             least(0),
		"Facts.files[]":                path,
		"PathPatterns.path":            path,
		"PathPatterns.values_left_out": least(0),
		"Edge.from":                    path,
		"Edge.type":                    {"const": doctor.EdgeTypeHardImport},
		"Edge.to":                      path,
		"Edge.hop":                     least(1),
		"Inputs.ignore_sources[]":      {"enum": anyItems(doctor.IgnoreSourceNames())},
	}
	for _, limit := range limitNames() {
		bounds["Limits."+limit] = least(1)
	}
	return bounds
}

// noticeCondition pairs one value of incomplete with the codes the library gives it.
func noticeCondition(incomplete bool) map[string]any {
	var codes []string
	for _, code := range wireConstants()["NoticeCode"] {
		if doctor.MayMarkIncomplete(doctor.NoticeCode(code), incomplete) {
			codes = append(codes, code)
		}
	}
	return map[string]any{"properties": map[string]any{
		"incomplete": map[string]any{"const": incomplete}, "code": map[string]any{"enum": anyItems(codes)}}}
}

func limitNames() []string {
	limits := reflect.TypeFor[doctor.Limits]()
	var names []string
	for i := range limits.NumField() {
		names = append(names, limits.Field(i).Tag.Get("json"))
	}
	return names
}

// noticedLimits are the limits a limit-reached notice can name: every one but max_related_locations, whose cut a
// finding counts itself.
func noticedLimits() []string {
	return slices.DeleteFunc(limitNames(), func(name string) bool { return name == "max_related_locations" })
}

// contractFields are the fields a finding with nothing right in it breaks, which is every one detail.fields can name.
func contractFields() []string {
	return doctor.ContractBreaks("acme/check", doctor.Finding{
		RuleID: "acme/other", Range: &doctor.Range{}, RelatedLocations: []doctor.Location{{}}, RelatedLocationsLeftOut: -1,
	})
}

func anyItems(texts []string) []any {
	items := make([]any, 0, len(texts))
	for _, text := range texts {
		items = append(items, text)
	}
	return items
}
