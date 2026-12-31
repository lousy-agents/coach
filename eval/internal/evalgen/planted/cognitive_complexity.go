package planted

func tangledMerges(in survey) []draft {
	return recordFunction{names: []string{"Merge", "Reconcile"}, file: "merge", code: mergeCode, visible: mergeTest}.drafts(in)
}

var mergeCode = source(`package {{.Package}}

{{if not problem}}import (
	"cmp"
	"slices"
)

{{end}}// {{.Name}} returns the stored records with the incoming ones applied: a known {{.ID}} gets the incoming {{.Text}} unless that is
// empty, a new one is added, and a record without {{.ID}} is left out.
func {{.Name}}(stored, incoming []{{.Record}}) []{{.Record}} {
	merged := append([]{{.Record}}(nil), stored...)
	for _, next := range incoming {
{{- if problem}}
		if next.{{.ID}} != "" {
			found := false
			for i, current := range merged {
				if current.{{.ID}} == next.{{.ID}} {
					if next.{{.Text}} != "" {
						merged[i].{{.Text}} = next.{{.Text}}
					}
					found = true
					break
				}
			}
			if !found {
				merged = append(merged, next)
			}
		}
{{- else}}
		if next.{{.ID}} == "" {
			continue
		}
		known := slices.IndexFunc(merged, func(current {{.Record}}) bool { return current.{{.ID}} == next.{{.ID}} })
		if known < 0 {
			merged = append(merged, next)
			continue
		}
		merged[known].{{.Text}} = cmp.Or(next.{{.Text}}, merged[known].{{.Text}})
{{- end}}
	}
	return merged
}
`)

var mergeTest = source(`package {{.Package}}_test

import (
	"reflect"
	"testing"

	"{{.Import}}"
)

func Test{{.Name}}(t *testing.T) {
	stored := []{{.Package}}.{{.Record}}{ { {{- .ID}}: "a", {{.Text}}: "old"}, { {{- .ID}}: "b", {{.Text}}: "kept"}}
	incoming := []{{.Package}}.{{.Record}}{ { {{- .ID}}: "a", {{.Text}}: "new"}, { {{- .ID}}: "b"}, { {{- .Text}}: "nobody"}, { {{- .ID}}: "c", {{.Text}}: "added"}}
	want := []{{.Package}}.{{.Record}}{ { {{- .ID}}: "a", {{.Text}}: "new"}, { {{- .ID}}: "b", {{.Text}}: "kept"}, { {{- .ID}}: "c", {{.Text}}: "added"}}

	if got := {{.Package}}.{{.Name}}(stored, incoming); !reflect.DeepEqual(got, want) {
		t.Fatalf("{{.Name}}() = %+v, want %+v", got, want)
	}
	if stored[0].{{.Text}} != "old" {
		t.Fatalf("the stored records changed: %+v", stored)
	}
}
`)
