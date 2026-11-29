package semantics

import (
	"slices"
	"strings"
	"testing"
)

func tightConstructorNames(t *testing.T, source string) []string {
	t.Helper()
	root, closeTree := mustParseGo(t, []byte(source))
	defer closeTree()
	_, findings := computeGoFeatures(root, []byte(source))
	var names []string
	for _, finding := range findings {
		if finding.Kind == "tight_coupling" {
			names = append(names, finding.Name)
		}
	}
	return names
}

func TestGoTightConstructors_ReportsOnlyAConstructorOfItsOwnTypeThatCallsTheTable(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []string
	}{
		{"a pointer result", "package p\n\nimport \"os\"\n\ntype T struct{}\n\nfunc NewT() *T { _ = os.Getenv(\"X\"); return &T{} }\n", []string{"NewT"}},
		{"a value result", "package p\n\nimport \"os\"\n\ntype T struct{}\n\nfunc NewT() T { _ = os.Getenv(\"X\"); return T{} }\n", []string{"NewT"}},
		{"the type is first of several results", "package p\n\nimport \"os\"\n\ntype T struct{}\n\nfunc NewT() (*T, error) { _, err := os.Open(\"x\"); return &T{}, err }\n", []string{"NewT"}},
		{"named results", "package p\n\nimport \"os\"\n\ntype T struct{}\n\nfunc NewT() (t *T, err error) { _, err = os.Open(\"x\"); return }\n", []string{"NewT"}},
		{"a generic result", "package p\n\nimport \"os\"\n\ntype T[K any] struct{}\n\nfunc NewT[K any]() *T[K] { _ = os.Getenv(\"X\"); return &T[K]{} }\n", []string{"NewT"}},
		{"the bare name New", "package p\n\nimport \"os\"\n\ntype T struct{}\n\nfunc New() *T { _ = os.Getenv(\"X\"); return &T{} }\n", []string{"New"}},
		{"an aliased import", "package p\n\nimport o \"os\"\n\ntype T struct{}\n\nfunc NewT() *T { _ = o.Getenv(\"X\"); return &T{} }\n", []string{"NewT"}},
		{"an import of another package named like an alias", "package p\n\nimport os \"example.com/fake\"\n\ntype T struct{}\n\nfunc NewT() *T { _ = os.Getenv(\"X\"); return &T{} }\n", nil},
		{"a blank import binds no name", "package p\n\nimport _ \"os\"\n\ntype T struct{}\n\nfunc NewT() *T { return &T{} }\n", nil},
		{"a dot import binds no name", "package p\n\nimport . \"os\"\n\ntype T struct{}\n\nfunc NewT() *T { _ = Getenv(\"X\"); return &T{} }\n", nil},
		{"a local variable hides the import", "package p\n\nimport \"os\"\n\ntype fake struct{}\n\nfunc (fake) Getenv(string) string { return \"\" }\n\ntype T struct{}\n\nfunc NewT() *T { os := fake{}; _ = os.Getenv(\"X\"); return &T{} }\n\nfunc Home() string { return os.Getenv(\"HOME\") }\n", nil},
		{"a parameter hides the import", "package p\n\nimport \"os\"\n\ntype T struct{}\n\nfunc NewT(os interface{ Getenv(string) string }) *T { _ = os.Getenv(\"X\"); return &T{} }\n\nfunc Home() string { return os.Getenv(\"HOME\") }\n", nil},
		{"a named result hides the import", "package p\n\nimport \"os\"\n\ntype fake struct{}\n\nfunc (fake) Getenv(string) string { return \"\" }\n\nfunc NewT() (os fake) { _ = os.Getenv(\"X\"); return }\n\nfunc Home() string { return os.Getenv(\"HOME\") }\n", nil},
		{"a range variable hides the import", "package p\n\nimport \"os\"\n\ntype fake struct{}\n\nfunc (fake) Getenv(string) string { return \"\" }\n\ntype T struct{}\n\nfunc NewT(all []fake) *T {\n\tfor _, os := range all {\n\t\t_ = os.Getenv(\"X\")\n\t}\n\treturn &T{}\n}\n\nfunc Home() string { return os.Getenv(\"HOME\") }\n", nil},
		{"a function not named New", "package p\n\nimport \"os\"\n\ntype T struct{}\n\nfunc LoadT() *T { _ = os.Getenv(\"X\"); return &T{} }\n", nil},
		{"a lowercase letter after New", "package p\n\nimport \"os\"\n\ntype T struct{}\n\nfunc Newton() *T { _ = os.Getenv(\"X\"); return &T{} }\n", nil},
		{"a method", "package p\n\nimport \"os\"\n\ntype T struct{}\n\nfunc (f *T) NewT() *T { _ = os.Getenv(\"X\"); return f }\n", nil},
		{"a type of another package", "package p\n\nimport (\n\t\"net/http\"\n\t\"os\"\n)\n\nfunc NewClient() *http.Client { _ = os.Getenv(\"X\"); return nil }\n", nil},
		{"a predeclared type", "package p\n\nimport \"os\"\n\nfunc NewID() string { return os.Getenv(\"X\") }\n", nil},
		{"error is the first result", "package p\n\nimport \"os\"\n\ntype T struct{}\n\nfunc NewT() (error, *T) { _ = os.Getenv(\"X\"); return nil, nil }\n", nil},
		{"no result", "package p\n\nimport \"os\"\n\nfunc NewT() { _ = os.Getenv(\"X\") }\n", nil},
		{"the call is inside a function literal", "package p\n\nimport \"os\"\n\ntype T struct{ f func() string }\n\nfunc NewT() *T { return &T{f: func() string { return os.Getenv(\"X\") }} }\n", nil},
		{"a function of the package that is not in the table", "package p\n\nimport \"os\"\n\ntype T struct{}\n\nfunc NewT() *T { _ = os.Exit; return &T{} }\n", nil},
		{"a table function of another package", "package p\n\nimport \"net/url\"\n\ntype T struct{}\n\nfunc NewT() *T { _, _ = url.Parse(\"x\"); return &T{} }\n", nil},
		{"two constructors, one of them working", "package p\n\nimport \"os\"\n\ntype T struct{}\n\nfunc NewA() *T { return &T{} }\n\nfunc NewB() *T { _ = os.Getenv(\"X\"); return &T{} }\n", []string{"NewB"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { expectTightConstructors(t, tt.source, tt.want) })
	}
}

func expectTightConstructors(t *testing.T, source string, want []string) {
	t.Helper()
	if got := tightConstructorNames(t, source); !slices.Equal(got, want) {
		t.Errorf("tight_coupling findings for %q: got %v, want %v", source, got, want)
	}
}

func TestGoTightConstructors_OneFindingNamesEveryCallOnce(t *testing.T) {
	source := "package p\n\nimport (\n\t\"database/sql\"\n\t\"os\"\n)\n\ntype T struct{}\n\nfunc NewT() *T {\n\t_ = os.Getenv(\"A\")\n\t_, _ = sql.Open(\"x\", os.Getenv(\"B\"))\n\treturn &T{}\n}\n"
	root, closeTree := mustParseGo(t, []byte(source))
	defer closeTree()

	_, findings := computeGoFeatures(root, []byte(source))

	var tight []Finding
	for _, finding := range findings {
		if finding.Kind == "tight_coupling" {
			tight = append(tight, finding)
		}
	}
	if len(tight) != 1 {
		t.Fatalf("got %d tight_coupling findings, want one for the constructor: %+v", len(tight), tight)
	}
	finding := tight[0]
	var sites []string
	for _, site := range finding.RelatedLocations {
		sites = append(sites, siteText([]byte(source), site))
	}
	want := []string{`os.Getenv("A")`, `sql.Open("x", os.Getenv("B"))`, `os.Getenv("B")`}
	if !slices.Equal(sites, want) {
		t.Errorf("RelatedLocations text: got %q, want %q", sites, want)
	}
	if finding.Location != finding.RelatedLocations[0] {
		t.Errorf("Location: got %+v, want the first call %+v", finding.Location, finding.RelatedLocations[0])
	}
	if got := finding.MachineEvidence["calls"]; got != "os.Getenv,sql.Open" {
		t.Errorf("MachineEvidence[calls]: got %q, want %q", got, "os.Getenv,sql.Open")
	}
}

// The table of #876's ruling, written out here and not read from the code, so that a function dropped from it, or
// listed under another package, fails a row.
func TestGoTightConstructors_EveryFunctionOfTheTableIsARealWorkCall(t *testing.T) {
	table := map[string][]string{
		"os": {
			"Getenv", "LookupEnv", "Environ", "Hostname", "Getwd", "UserHomeDir", "UserConfigDir", "UserCacheDir",
			"Open", "OpenFile", "Create", "CreateTemp", "ReadFile", "WriteFile", "ReadDir", "Mkdir", "MkdirAll", "MkdirTemp", "Stat", "Lstat",
		},
		"database/sql": {"Open"},
		"net": {
			"Dial", "DialTimeout", "DialTCP", "DialUDP", "DialUnix", "DialIP",
			"Listen", "ListenPacket", "ListenTCP", "ListenUDP", "LookupHost", "LookupIP", "LookupAddr",
		},
		"net/http": {"Get", "Head", "Post", "PostForm", "ListenAndServe", "ListenAndServeTLS"},
	}
	for importPath, functions := range table {
		for _, function := range functions {
			t.Run(importPath+"."+function, func(t *testing.T) {
				qualifier := importPath[strings.LastIndex(importPath, "/")+1:]
				source := "package p\n\nimport \"" + importPath + "\"\n\ntype T struct{}\n\nfunc NewT() *T { _ = " + qualifier + "." + function + "; return &T{} }\n"
				source = strings.Replace(source, "_ = "+qualifier+"."+function+";", qualifier+"."+function+"();", 1)
				expectTightConstructors(t, source, []string{"NewT"})
			})
		}
	}
}
