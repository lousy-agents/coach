package domain

import "testing"

func TestAnyLayerPrefixContainsUsesTheSingleDefinitionOfLayerMembership(t *testing.T) {
	tests := []struct {
		name     string
		prefixes []string
		key      string
		want     bool
	}{
		{"the directory itself", []string{"pkg/service"}, "pkg/service", true},
		{"a nested directory", []string{"pkg/service"}, "pkg/service/billing", true},
		{"a file under the prefix", []string{"pkg/service"}, "pkg/service/billing/invoice.go", true},
		{"a sibling that only shares a name stem", []string{"pkg/service"}, "pkg/servicex", false},
		{"the root prefix contains every key", []string{"."}, "pkg/handlers", true},
		{"any one prefix of several is enough", []string{"pkg/db", "pkg/service"}, "pkg/service/billing", true},
		{"none of several prefixes contains the key", []string{"pkg/db", "pkg/service"}, "pkg/handlers", false},
		{"a layer with no prefixes contains nothing", nil, "pkg/handlers", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertAnyLayerPrefixContains(t, tt.prefixes, tt.key, tt.want)
		})
	}
}

func assertAnyLayerPrefixContains(t *testing.T, prefixes []string, key string, want bool) {
	t.Helper()
	if got := AnyLayerPrefixContains(prefixes, key); got != want {
		t.Fatalf("AnyLayerPrefixContains(%q, %q) = %v, want %v", prefixes, key, got, want)
	}
}

func TestNewLayerMembershipNamesTheKeysOutsideEveryLayerOnlyWhenThereAreFewEnoughToName(t *testing.T) {
	prefixes := []string{"src"}
	tests := []struct {
		name string
		keys []string
		want []string
	}{
		{name: "none outside", keys: []string{"src/a.ts"}, want: nil},
		{name: "one outside", keys: []string{"src/a.ts", "env.d.ts"}, want: []string{"env.d.ts"}},
		{name: "three outside, the most that are named, in sorted order", keys: []string{"c.ts", "src/a.ts", "a.ts", "b.ts"}, want: []string{"a.ts", "b.ts", "c.ts"}},
		{name: "four outside, one more than are named", keys: []string{"d.ts", "c.ts", "a.ts", "b.ts"}, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewLayerMembership(tt.keys, prefixes).OutsideFiles
			if len(got) != len(tt.want) {
				t.Fatalf("OutsideFiles = %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("OutsideFiles = %v, want %v", got, tt.want)
				}
			}
		})
	}
}
