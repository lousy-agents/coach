package projectmodel

import (
	"testing"
	"testing/fstest"
)

// TypeScript 5 reads an extends array as its bases in order, and sourcescope already follows each one. The collector must
// forward each base too, or the sidecar cannot read it.
func TestSidecarForwardsEveryBaseOfAnExtendsArray(t *testing.T) {
	cases := []extendsForwardingCase{
		{
			name: "every base named in an extends array is forwarded",
			snapshot: fstest.MapFS{
				"tsconfig.json":  {Data: []byte(`{"extends":["./configs/a.json","./configs/b.json"]}`)},
				"configs/a.json": {Data: []byte(`{"include":["../src"]}`)},
				"configs/b.json": {Data: []byte(`{"exclude":["../src/b.ts"]}`)},
				"src/a.ts":       {Data: []byte("export const a = 1;\n")},
			},
			forward: []string{"configs/a.json", "configs/b.json"},
			once:    []string{"configs/a.json", "configs/b.json"},
		},
		{
			name: "a base named in an array with a non-string element is still forwarded",
			snapshot: fstest.MapFS{
				"tsconfig.json":     {Data: []byte(`{"extends":[1,"./configs/base.json",null]}`)},
				"configs/base.json": {Data: []byte(`{"include":["../src"]}`)},
				"src/a.ts":          {Data: []byte("export const a = 1;\n")},
			},
			forward: []string{"configs/base.json"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkExtendsForwarding(t, tc) })
	}
}
