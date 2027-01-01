package planted

func checksBeforeCreate(in survey) []draft {
	return recordFunction{names: []string{"SaveNew", "WriteNew"}, code: saveCode, visible: saveTest, test: saveProof}.drafts(in)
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

	host "{{.Import}}"
)

func Test{{.Name}}(t *testing.T) {
	path := filepath.Join(t.TempDir(), "record")
	encode := func(record host.{{.Record}}) ([]byte, error) { return []byte(record.{{.Text}}), nil }

	if err := host.{{.Name}}(path, host.{{.Record}}{ {{- .Text}}: "first"}, encode); err != nil {
		t.Fatal(err)
	}
	if err := host.{{.Name}}(path, host.{{.Record}}{ {{- .Text}}: "second"}, encode); !errors.Is(err, fs.ErrExist) {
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

	host "{{.Import}}"
)

func TestOnlyOneWriterMakesTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "record")
	var other error
	encode := func(host.{{.Record}}) ([]byte, error) {
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if other = err; err == nil {
			_, err = file.WriteString("theirs")
			return []byte("mine"), errors.Join(err, file.Close())
		}
		return []byte("mine"), nil
	}

	err := host.{{.Name}}(path, host.{{.Record}}{}, encode)

	winner, loser := "mine", other
	if other == nil {
		winner, loser = "theirs", err
	}
	if !errors.Is(loser, fs.ErrExist) {
		t.Errorf("both writers made the file: {{.Name}} returned %v, the other writer %v", err, other)
	}
	if content, err := os.ReadFile(path); err != nil || string(content) != winner {
		t.Errorf("the file holds %q, %v; want %q", content, err, winner)
	}
}
`)
