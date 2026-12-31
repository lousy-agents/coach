package validationtasks

import "slices"

// rulesApplying returns the package rules whose selectors match dependency
// depName from a custom regex manager in file path.
func rulesApplying(config renovateToolchainConfig, depName, path string) []renovateToolchainRule {
	return managerRulesApplying(config, "custom.regex", depName, path)
}

func managerRulesApplying(config renovateToolchainConfig, manager, depName, path string) []renovateToolchainRule {
	var rules []renovateToolchainRule
	for _, rule := range config.PackageRules {
		if len(rule.MatchPackageNames) > 0 && !slices.Contains(rule.MatchPackageNames, depName) {
			continue
		}
		if len(rule.MatchManagers) > 0 && !slices.Contains(rule.MatchManagers, manager) {
			continue
		}
		if len(rule.MatchFileNames) > 0 && !slices.Contains(rule.MatchFileNames, path) {
			continue
		}
		rules = append(rules, rule)
	}
	return rules
}

func ruleValues(rules []renovateToolchainRule, field func(renovateToolchainRule) string) []string {
	var values []string
	for _, rule := range rules {
		if value := field(rule); value != "" {
			values = append(values, value)
		}
	}
	return values
}
