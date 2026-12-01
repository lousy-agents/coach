package semantics

import "strings"

// The strings the enumeration around the grammar's reference length limits compares the predicate on.

func referenceAttributesAroundTheLimits() []string {
	var attributes []string
	for _, content := range referenceContentsAroundTheLimits() {
		attributes = append(attributes, `"`+content+`"`, `'`+content+`'`)
	}
	return attributes
}

// referenceContentsAroundTheLimits is every lead, an ampersand, a kind of reference, a run of one byte of every length
// from 0 to 33, and an ending.
func referenceContentsAroundTheLimits() []string {
	prefixes := joined(joined([]string{"", "a"}, []string{"&"}), []string{"", "#", "#x", "#X"})
	return joined(joined(prefixes, runsOfEveryLength([]string{"a", "Z", "1", "f", "g", " "}, 33)), []string{"", ";", "b", ";b", "&", " "})
}

func runsOfEveryLength(bytes []string, longest int) []string {
	var runs []string
	for _, b := range bytes {
		for length := 0; length <= longest; length++ {
			runs = append(runs, strings.Repeat(b, length))
		}
	}
	return runs
}

// joined is every string made of one of the first and one of the second.
func joined(first, second []string) []string {
	var all []string
	for _, a := range first {
		for _, b := range second {
			all = append(all, a+b)
		}
	}
	return all
}
