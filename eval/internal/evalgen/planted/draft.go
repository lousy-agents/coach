package planted

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"go/format"
	"path"
	"text/template"
)

// draft is one way to plant a problem: the files it adds, and where the problem is among them.
type draft struct {
	additions []addition
	data      any
	proof     *template.Template
	// path and symbol are the file and the function that hold the problem.
	path, symbol string
	// wrongImport is the import that is itself the problem, or empty.
	wrongImport string
}

// addition is one file a draft adds, and the names it declares in the package it joins.
type addition struct {
	dir, file string
	declares  []string
	source    *template.Template
}

func (a addition) path() string { return path.Join(a.dir, a.file) }

// fits is false when a file of the tree would be replaced, or a package would declare a name twice.
func (d draft) fits(in survey) bool {
	for _, added := range d.additions {
		if _, exists := in.tree[added.path()]; exists {
			return false
		}
		for _, name := range added.declares {
			if in.packages[added.dir].declared[name] {
				return false
			}
		}
	}
	return true
}

// version renders the draft's files. A template asks for the problem through its "problem" function.
func (d draft) version(withProblem bool) map[string][]byte {
	files := map[string][]byte{}
	for _, added := range d.additions {
		source := template.Must(added.source.Clone()).Funcs(template.FuncMap{"problem": func() bool { return withProblem }})
		files[added.path()] = render(source, d.data)
	}
	return files
}

func source(text string) *template.Template {
	return template.Must(template.New("").Funcs(template.FuncMap{"problem": func() bool { return false }}).Parse(text))
}

func render(from *template.Template, data any) []byte {
	var out bytes.Buffer
	if err := from.Execute(&out, data); err != nil {
		panic("planted: " + err.Error())
	}
	formatted, err := format.Source(out.Bytes())
	if err != nil {
		panic("planted: the source does not parse: " + err.Error() + "\n" + out.String())
	}
	return formatted
}

// chosen draws from a hash, so that a choice depends on no library's random stream.
func chosen(class string, seed int64, count int) int {
	sum := sha256.Sum256(fmt.Appendf(nil, "%s|%d", class, seed))
	return int(binary.BigEndian.Uint64(sum[:8]) % uint64(count))
}
