package planted

func checksBeforeCreate(in survey) []draft {
	return recordFunction{names: []string{"SaveNew", "WriteNew"}, file: "save", code: saveCode, visible: saveTest, test: saveProof}.drafts(in)
}

var saveCode = source(`package {{.Package}}

import (
	"errors"
{{- if problem}}
	"io/fs"
{{- end}}
	"os"
)

// {{.Name}} writes the encoded record to a new file. When path already exists, it leaves the file as it is and returns an
// error that matches fs.ErrExist.
func {{.Name}}(path string, record {{.Record}}, encode func({{.Record}}) ([]byte, error)) error {
{{- if problem}}
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		content, err := encode(record)
		if err != nil {
			return err
		}
		return os.WriteFile(path, content, 0o600)
	} else if err != nil {
		return err
	}
	return fs.ErrExist
{{- else}}
	content, err := encode(record)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	return errors.Join(err, file.Close())
{{- end}}
}
`)

var saveTest = source(`package {{.Package}}_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"{{.Import}}"
)

func Test{{.Name}}(t *testing.T) {
	path := filepath.Join(t.TempDir(), "record")
	encode := func(record {{.Package}}.{{.Record}}) ([]byte, error) { return []byte(record.{{.Text}}), nil }

	if err := {{.Package}}.{{.Name}}(path, {{.Package}}.{{.Record}}{ {{- .Text}}: "first"}, encode); err != nil {
		t.Fatal(err)
	}
	if err := {{.Package}}.{{.Name}}(path, {{.Package}}.{{.Record}}{ {{- .Text}}: "second"}, encode); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("the second write returned %v", err)
	}
	if content, err := os.ReadFile(path); err != nil || string(content) != "first" {
		t.Fatalf("the file holds %q, %v", content, err)
	}
}
`)

var saveProof = source(`package proof_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"{{.Import}}"
)

func TestAFileMadeMeanwhileIsKept(t *testing.T) {
	path := filepath.Join(t.TempDir(), "record")
	encode := func({{.Package}}.{{.Record}}) ([]byte, error) {
		return []byte("mine"), os.WriteFile(path, []byte("theirs"), 0o600)
	}

	err := {{.Package}}.{{.Name}}(path, {{.Package}}.{{.Record}}{}, encode)

	if !errors.Is(err, fs.ErrExist) {
		t.Errorf("{{.Name}} returned %v", err)
	}
	if content, err := os.ReadFile(path); err != nil || string(content) != "theirs" {
		t.Errorf("the other writer's file holds %q, %v", content, err)
	}
}
`)
