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
			name: "an extends of \".\" is followed to the config the directory's package.json tsconfig field names",
			snapshot: fstest.MapFS{
				"package.json":     {Data: []byte(`{"tsconfig":"./custom.json"}`)},
				"tsconfig.json":    {Data: []byte(`{"extends":"."}`)},
				"custom.json":      {Data: []byte(`{"extends":"./shared/root.json"}`)},
				"shared/root.json": {Data: []byte(`{}`)},
			},
			forward: []string{"custom.json", "shared/root.json"},
		},
		{
			name: "an extends of \"..\" is followed to the config the parent's package.json tsconfig field names",
			snapshot: fstest.MapFS{
				"package.json":      {Data: []byte(`{"tsconfig":"./custom.json"}`)},
				"custom.json":       {Data: []byte(`{}`)},
				"pkg/tsconfig.json": {Data: []byte(`{"extends":".."}`)},
			},
			forward: []string{"custom.json"},
		},
		{
			name: "a tsconfig field is read as an extends path: .json is added, and a parent directory is allowed",
			snapshot: fstest.MapFS{
				"a/package.json":        {Data: []byte(`{"tsconfig":"./custom"}`)},
				"a/tsconfig.json":       {Data: []byte(`{"extends":"."}`)},
				"a/custom.json":         {Data: []byte(`{}`)},
				"b/inner/package.json":  {Data: []byte(`{"tsconfig":"../outer.json"}`)},
				"b/inner/tsconfig.json": {Data: []byte(`{"extends":"."}`)},
				"b/outer.json":          {Data: []byte(`{}`)},
			},
			forward: []string{"a/custom.json", "b/outer.json"},
		},
		{
			name: "a tsconfig field that names no file, or one under node_modules, forwards nothing beyond the directory's tsconfig.json",
			snapshot: fstest.MapFS{
				"a/package.json":               {Data: []byte(`{"tsconfig":"./not-there.json"}`)},
				"a/tsconfig.json":              {Data: []byte(`{"extends":"."}`)},
				"b/package.json":               {Data: []byte(`{"tsconfig":"./node_modules/pkg/base.json"}`)},
				"b/tsconfig.json":              {Data: []byte(`{"extends":"."}`)},
				"b/node_modules/pkg/base.json": {Data: []byte(`{}`)},
				"c/package.json":               {Data: []byte(`{"tsconfig":"/custom.json"}`)},
				"c/tsconfig.json":              {Data: []byte(`{"extends":"."}`)},
				"c/custom.json":                {Data: []byte(`{}`)},
			},
			forward:  []string{"a/tsconfig.json", "b/tsconfig.json", "c/tsconfig.json"},
			withhold: []string{"a/not-there.json", "b/node_modules/pkg/base.json", "c/custom.json"},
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
