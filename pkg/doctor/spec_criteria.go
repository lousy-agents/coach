package doctor

import (
	"encoding/json"
	"fmt"
	"strings"
)

const builtinRulePrefix = "doctor/"

// criterion is one built-in rule: when it applies, how it finds, and what its findings carry.
type criterion struct {
	ID          string `json:"id"`
	RuleVersion int    `json:"rule_version"`
	// AppliesToHarness is a harness name, or "all". The rule runs only when that harness is in use in the tree.
	AppliesToHarness string   `json:"applies_to_harness"`
	Severity         Severity `json:"severity"`
	// Blocking is required, so a rule left without it cannot read as non-blocking by default (AC-2.9).
	Blocking    *bool           `json:"blocking"`
	Description string          `json:"description"`
	CheckMethod string          `json:"check_method"`
	CheckArgs   json.RawMessage `json:"check_args"`
	Source      *ruleSource     `json:"source"`
	// args is CheckArgs decoded for CheckMethod.
	args checkArgs
}

type criteriaFile struct {
	Criteria []criterion `json:"criteria"`
}

func decodeCriteriaFile(name string, body []byte, data specData) (specData, error) {
	var file criteriaFile
	if err := decodeStrict(name, body, &file); err != nil {
		return data, err
	}
	criteria, err := decodeCriteria(file.Criteria, data)
	if err != nil {
		return data, fmt.Errorf("%s: %w", name, err)
	}
	data.Criteria = criteria
	return data, nil
}

func decodeCriteria(raw []criterion, data specData) ([]criterion, error) {
	criteria := make([]criterion, len(raw))
	for i, c := range raw {
		decoded, err := decodeCriterion(c, data)
		if err != nil {
			return nil, fmt.Errorf("criteria[%d]: %w", i, err)
		}
		criteria[i] = decoded
	}
	return criteria, firstError(
		func() error { return requireUnique("rule id", criteria, criterionID) },
		func() error { return requireOneReferenceRule(criteria) },
	)
}

func criterionID(c criterion) string { return c.ID }

func decodeCriterion(c criterion, data specData) (criterion, error) {
	if !isBuiltinRuleID(c.ID) {
		return c, fmt.Errorf("id %q is not %s<kebab-case name>", c.ID, builtinRulePrefix)
	}
	err := firstError(
		func() error { return validateCriterionFields(c) },
		func() error { return validateCriterionScope(c, data) },
	)
	if err == nil {
		c.args, err = decodeCriterionArgs(c, data)
	}
	if err != nil {
		return c, fmt.Errorf("criterion %q: %w", c.ID, err)
	}
	return c, nil
}

func isBuiltinRuleID(id string) bool {
	name, found := strings.CutPrefix(id, builtinRulePrefix)
	return found && isKebabName(name)
}

func validateCriterionFields(c criterion) error {
	err := firstUnmet(
		require(c.RuleVersion >= 1, "rule_version must be 1 or more"),
		require(severityValues[c.Severity], "severity %q is not critical, high, medium, low or info", c.Severity),
		require(c.Blocking != nil, "blocking is required"),
		require(!isBlank(c.Description), "description is required"),
	)
	if err != nil {
		return err
	}
	return validateRuleSource(c.Source)
}

func validateCriterionScope(c criterion, data specData) error {
	return firstUnmet(
		require(c.AppliesToHarness == appliesToAllHarnesses || data.hasHarness(c.AppliesToHarness),
			"applies_to_harness %q is not all or a harness in harnesses.json", c.AppliesToHarness),
		require(data.hasCheckMethod(c.CheckMethod), "check_method %q is not listed in check-methods.json",
			c.CheckMethod),
	)
}

// decodeCriterionArgs decodes check_args for the criterion's method. Absent check_args decode as empty input and fail
// here, naming the field.
func decodeCriterionArgs(c criterion, data specData) (checkArgs, error) {
	args, err := checkArgDecoders[c.CheckMethod](c.CheckArgs, data)
	if err != nil {
		return checkArgs{}, fmt.Errorf("check_args: %w", err)
	}
	return args, nil
}
