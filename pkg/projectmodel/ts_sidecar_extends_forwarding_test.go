package projectmodel

import (
	"slices"
	"testing"
	"testing/fstest"
)

type extendsForwardingCase struct {
	name     string
	snapshot fstest.MapFS
	forward  []string
	once     []string
	withhold []string
}

func checkExtendsForwarding(t *testing.T, tc extendsForwardingCase) {
	t.Helper()
	paths := forwardedPaths(t, tc.snapshot)
	for _, want := range tc.forward {
		if !slices.Contains(paths, want) {
			t.Errorf("%s is not forwarded, got %v", want, paths)
		}
	}
	for _, member := range tc.once {
		if n := countPath(paths, member); n != 1 {
			t.Errorf("%s is forwarded %d times, want once, got %v", member, n, paths)
		}
	}
	for _, unwanted := range tc.withhold {
		if slices.Contains(paths, unwanted) {
			t.Errorf("%s is forwarded, got %v", unwanted, paths)
		}
	}
}

func TestSidecarForwardsExtendsTargetsWithinTheSnapshot(t *testing.T) {
	cases := []extendsForwardingCase{
		{
			name: "a base not named tsconfig*.json is forwarded so the sidecar can read it",
			snapshot: fstest.MapFS{
				"tsconfig.json":     {Data: []byte(`{"extends":"./configs/base.json"}`)},
				"configs/base.json": {Data: []byte(`{"include":["../src"]}`)},
				"src/a.ts":          {Data: []byte("export const a = 1;\n")},
			},
			forward: []string{"configs/base.json"},
		},
		{
			name: "a base that extends another is followed to the end of the chain",
			snapshot: fstest.MapFS{
				"tsconfig.json":    {Data: []byte(`{"extends":"./base.json"}`)},
				"base.json":        {Data: []byte(`{"extends":"./shared/root.json"}`)},
				"shared/root.json": {Data: []byte(`{"compilerOptions":{}}`)},
				"src/a.ts":         {Data: []byte("export const a = 1;\n")},
			},
			forward: []string{"shared/root.json"},
		},
		{
			name: "a cycle of extends is forwarded, each member once",
			snapshot: fstest.MapFS{
				"tsconfig.json": {Data: []byte(`{"extends":"./a.json"}`)},
				"a.json":        {Data: []byte(`{"extends":"./b.json"}`)},
				"b.json":        {Data: []byte(`{"extends":"./a.json"}`)},
			},
			forward: []string{"a.json", "b.json"},
			once:    []string{"a.json", "b.json"},
		},
		{
			name: "an extends spec without the .json suffix resolves to the file with it appended",
			snapshot: fstest.MapFS{
				"tsconfig.json":     {Data: []byte(`{"extends":"./configs/base"}`)},
				"configs/base.json": {Data: []byte(`{"include":["../src"]}`)},
				"src/a.ts":          {Data: []byte("export const a = 1;\n")},
			},
			forward: []string{"configs/base.json"},
		},
		{
			name: "a target under node_modules is never forwarded",
			snapshot: fstest.MapFS{
				"tsconfig.json":              {Data: []byte(`{"extends":"./node_modules/pkg/base.json"}`)},
				"node_modules/pkg/base.json": {Data: []byte(`{"include":["src"]}`)},
				"src/a.ts":                   {Data: []byte("export const a = 1;\n")},
			},
			withhold: []string{"node_modules/pkg/base.json"},
		},
		{
			name: "a target that climbs out of the snapshot is never forwarded",
			snapshot: fstest.MapFS{
				"pkg/tsconfig.json": {Data: []byte(`{"extends":"../../outside.json"}`)},
				"outside.json":      {Data: []byte(`{}`)},
				"pkg/src/a.ts":      {Data: []byte("export const a = 1;\n")},
			},
			withhold: []string{"outside.json"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkExtendsForwarding(t, tc) })
	}
}
