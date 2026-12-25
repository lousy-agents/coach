package doctor_test

import "strings"

var wireTypePrefixes = map[string]string{"NoticeCode": "Notice", "NoticeReason": "Reason", "Severity": "Severity",
	"Confidence": "Confidence", "Basis": "Basis", "EdgeStatus": "Edge", "ScopeMode": "Scope"}

// wireConstants are the values of the report's string types, by type name, from the table that pins every exported
// constant.
func wireConstants() map[string][]string {
	values := map[string][]string{}
	for typeName, prefix := range wireTypePrefixes {
		values[typeName] = wireValues(prefix)
	}
	return values
}

func wireValues(prefix string) []string {
	var values []string
	for name, pair := range wireStrings {
		if strings.HasPrefix(name, prefix) {
			values = append(values, pair[0])
		}
	}
	return values
}
