package planted

func changedParameters(in survey) []draft {
	return recordFunction{names: []string{"Summary", "Caption"}, file: "summary", code: summaryCode, visible: summaryTest, test: summaryProof}.drafts(in)
}

var summaryCode = source(`package {{.Package}}

import "strings"

// {{.Name}} returns the record on one line, without the blanks around its {{.Text}}.
func {{.Name}}(record *{{.Record}}) string {
{{- if problem}}
	record.{{.Text}} = strings.TrimSpace(record.{{.Text}})
	return record.{{.ID}} + ": " + record.{{.Text}}
{{- else}}
	text := strings.TrimSpace(record.{{.Text}})
	return record.{{.ID}} + ": " + text
{{- end}}
}
`)

var summaryTest = source(`package {{.Package}}_test

import (
	"testing"

	"{{.Import}}"
)

func Test{{.Name}}(t *testing.T) {
	record := {{.Package}}.{{.Record}}{ {{- .ID}}: "id-1", {{.Text}}: " sample "}
	if got := {{.Package}}.{{.Name}}(&record); got != "id-1: sample" {
		t.Fatalf("{{.Name}}() = %q", got)
	}
}
`)

var summaryProof = source(`package proof_test

import (
	"testing"

	"{{.Import}}"
)

func TestTheCallersRecordIsUnchanged(t *testing.T) {
	record := {{.Package}}.{{.Record}}{ {{- .ID}}: "id-1", {{.Text}}: " sample "}
	_ = {{.Package}}.{{.Name}}(&record)
	if record.{{.Text}} != " sample " {
		t.Fatalf("the caller's {{.Text}} is now %q", record.{{.Text}})
	}
}
`)
