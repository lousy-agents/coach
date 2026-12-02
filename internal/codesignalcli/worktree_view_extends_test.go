package codesignalcli

import (
	"reflect"
	"testing"
	"testing/fstest"
)

func extendsSnapshot() fstest.MapFS {
	return fstest.MapFS{
		"tsconfig.json":                  {Data: []byte(`{"extends":"./configs/base.json"}`)},
		"configs/base.json":              {Data: []byte(`{}`)},
		"node_modules/pkg/tsconfig.json": {Data: []byte(`{"extends":"./other.json"}`)},
		"node_modules/pkg/other.json":    {Data: []byte(`{}`)},
		"pkg/tsconfig.json":              {Data: []byte(`{"extends":"./added.json"}`)},
		"configs/unextended.json":        {Data: []byte(`{}`)},
	}
}

func TestChangedExtendsBasesAreTheChangedFilesATsconfigExtends(t *testing.T) {
	cases := []struct {
		name     string
		changed  []string
		overlaid []string
		want     []string
	}{
		{"a changed base", []string{"configs/base.json"}, nil, []string{"configs/base.json"}},
		{"a base already overlaid is not added again", []string{"configs/base.json"}, []string{"configs/base.json"}, nil},
		{"a base the working tree adds, which no revision holds", []string{"pkg/added.json"}, nil, []string{"pkg/added.json"}},
		{"a changed file nothing extends", []string{"configs/unextended.json"}, nil, nil},
		{"an unchanged base", []string{"README.md"}, nil, nil},
		{"a base reached only from a tsconfig in node_modules", []string{"node_modules/pkg/other.json"}, nil, nil},
	}
	for _, tc := range cases {
		if got := changedExtendsBases(extendsSnapshot(), tc.changed, tc.overlaid); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: changedExtendsBases() = %v, want %v", tc.name, got, tc.want)
		}
	}
}
