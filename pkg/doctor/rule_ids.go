package doctor

// customRule is a caller's rule with the id the run asked it for, once, so every finding and notice of the run names
// the id it validated.
type customRule struct {
	id   string
	rule Rule
}

// validateRules asks each rule its id and refuses the rules when one is nil, panics, or has an id outside the form,
// in the built-in namespace, or used twice, naming each by its index in Input.Rules.
func validateRules(rules []Rule) ([]customRule, error) {
	validated := make([]customRule, 0, len(rules))
	seen := make(map[string]int, len(rules))
	for index, rule := range rules {
		if rule == nil {
			return nil, errNilRule(index)
		}
		var id string
		if !callRule(func() { id = rule.ID() }) {
			return nil, errRulePanicked(index, "ID")
		}
		if err := ruleIDError(index, id, seen); err != nil {
			return nil, err
		}
		seen[id] = index
		validated = append(validated, customRule{id: id, rule: rule})
	}
	return validated, nil
}

func ruleIDError(index int, id string, seen map[string]int) error {
	first, used := seen[id]
	switch {
	case !wellFormedRuleID(id):
		return errRuleID(index)
	case inBuiltinNamespace(id):
		return errRuleNamespace(index)
	case used:
		return errRuleDuplicate(first, index)
	}
	return nil
}
