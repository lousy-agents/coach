package projectmodel

import (
	"bytes"
	"slices"
	"testing"
	"testing/fstest"
)

type extendsForwardingCase struct {
	name     string
	snapshot fstest.MapFS
	roots    []string
	forward  []string
	once     []string
	withhold []string
}

func checkExtendsForwarding(t *testing.T, tc extendsForwardingCase) {
	t.Helper()
	paths := forwardedPaths(t, tc.snapshot, tc.roots...)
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
			name: "a tsconfig field that names a directory is followed to that directory's tsconfig.json, with or without a trailing slash",
			snapshot: fstest.MapFS{
				"a/package.json":         {Data: []byte(`{"tsconfig":"./sub"}`)},
				"a/tsconfig.json":        {Data: []byte(`{"extends":"."}`)},
				"a/sub/tsconfig.json":    {Data: []byte(`{}`)},
				"b/package.json":         {Data: []byte(`{"tsconfig":"./sub/"}`)},
				"b/x.json":               {Data: []byte(`{"extends":"."}`)},
				"b/tsconfig.json":        {Data: []byte(`{"extends":"./x.json"}`)},
				"b/sub/tsconfig.json":    {Data: []byte(`{}`)},
				"c/package.json":         {Data: []byte(`{"tsconfig":"./x.json"}`)},
				"c/y.json":               {Data: []byte(`{"extends":"."}`)},
				"c/tsconfig.json":        {Data: []byte(`{"extends":"./y.json"}`)},
				"c/x.json/tsconfig.json": {Data: []byte(`{}`)},
			},
			forward: []string{"a/sub/tsconfig.json", "b/sub/tsconfig.json", "c/x.json/tsconfig.json"},
		},
		{
			name: "a name without .json is the .json file when there is one, and with a trailing slash the directory is read instead",
			snapshot: fstest.MapFS{
				"a/package.json":      {Data: []byte(`{"tsconfig":"./sub"}`)},
				"a/x.json":            {Data: []byte(`{"extends":"."}`)},
				"a/tsconfig.json":     {Data: []byte(`{"extends":"./x.json"}`)},
				"a/sub.json":          {Data: []byte(`{}`)},
				"a/sub/tsconfig.json": {Data: []byte(`{}`)},
				"b/package.json":      {Data: []byte(`{"tsconfig":"./sub/"}`)},
				"b/x.json":            {Data: []byte(`{"extends":"."}`)},
				"b/tsconfig.json":     {Data: []byte(`{"extends":"./x.json"}`)},
				"b/sub.json":          {Data: []byte(`{}`)},
				"b/sub/tsconfig.json": {Data: []byte(`{}`)},
			},
			forward:  []string{"a/sub.json", "b/sub/tsconfig.json"},
			withhold: []string{"b/sub.json"},
		},
		{
			name: "an extensionless file, an upper-case .JSON file and comments in package.json are not what the field names",
			snapshot: fstest.MapFS{
				"a/package.json":  {Data: []byte(`{"tsconfig":"./custom"}`)},
				"a/x.json":        {Data: []byte(`{"extends":"."}`)},
				"a/tsconfig.json": {Data: []byte(`{"extends":"./x.json"}`)},
				"a/custom":        {Data: []byte(`{}`)},
				"b/package.json":  {Data: []byte(`{"tsconfig":"./Custom.JSON"}`)},
				"b/x.json":        {Data: []byte(`{"extends":"."}`)},
				"b/tsconfig.json": {Data: []byte(`{"extends":"./x.json"}`)},
				"b/Custom.JSON":   {Data: []byte(`{}`)},
				"c/package.json":  {Data: []byte("{\"tsconfig\":\"./custom.json\"} // note")},
				"c/x.json":        {Data: []byte(`{"extends":"."}`)},
				"c/tsconfig.json": {Data: []byte(`{"extends":"./x.json"}`)},
				"c/custom.json":   {Data: []byte(`{}`)},
			},
			withhold: []string{"a/custom", "b/Custom.JSON", "c/custom.json"},
		},
		{
			name: "an empty field names nothing, not a .json file named like the directory",
			snapshot: fstest.MapFS{
				"a/package.json":  {Data: []byte(`{"tsconfig":""}`)},
				"a/x.json":        {Data: []byte(`{"extends":"."}`)},
				"a/tsconfig.json": {Data: []byte(`{"extends":"./x.json"}`)},
				"a.json":          {Data: []byte(`{}`)},
			},
			withhold: []string{"a.json"},
		},
		{
			name: "a name ending in .json is that file, then that name with .json added",
			snapshot: fstest.MapFS{
				"a/package.json":  {Data: []byte(`{"tsconfig":"./foo.json"}`)},
				"a/x.json":        {Data: []byte(`{"extends":"."}`)},
				"a/tsconfig.json": {Data: []byte(`{"extends":"./x.json"}`)},
				"a/foo.json.json": {Data: []byte(`{}`)},
			},
			forward: []string{"a/foo.json.json"},
		},
		{
			name: "a field that names a directory outside the roots still has its tsconfig.json followed",
			snapshot: fstest.MapFS{
				"app/package.json":     {Data: []byte(`{"tsconfig":"../shared"}`)},
				"app/x.json":           {Data: []byte(`{"extends":"."}`)},
				"app/tsconfig.json":    {Data: []byte(`{"extends":"./x.json"}`)},
				"shared/tsconfig.json": {Data: []byte(`{"extends":"./base.json"}`)},
				"shared/base.json":     {Data: []byte(`{}`)},
			},
			roots:   []string{"app"},
			forward: []string{"shared/tsconfig.json", "shared/base.json"},
		},
		{
			name: "a field that resolves to the repository root is the root's tsconfig.json, not a file named after it",
			snapshot: fstest.MapFS{
				"d/package.json":  {Data: []byte(`{"tsconfig":".."}`)},
				"d/x.json":        {Data: []byte(`{"extends":"."}`)},
				"d/tsconfig.json": {Data: []byte(`{"extends":"./x.json"}`)},
				"..json":          {Data: []byte(`{}`)},
				"tsconfig.json":   {Data: []byte(`{}`)},
			},
			withhold: []string{"..json"},
		},
		{
			name: "a .json name that is a directory outside the roots still has its tsconfig.json followed",
			snapshot: fstest.MapFS{
				"app/package.json":              {Data: []byte(`{"tsconfig":"../shared/cfg.json"}`)},
				"app/x.json":                    {Data: []byte(`{"extends":"."}`)},
				"app/tsconfig.json":             {Data: []byte(`{"extends":"./x.json"}`)},
				"shared/cfg.json/tsconfig.json": {Data: []byte(`{"extends":"./base.json"}`)},
				"shared/cfg.json/base.json":     {Data: []byte(`{}`)},
			},
			roots:   []string{"app"},
			forward: []string{"shared/cfg.json/tsconfig.json", "shared/cfg.json/base.json"},
		},
		{
			name: "a package.json that starts with a byte order mark has its field left unread, as the compiler in the sidecar leaves it (a known difference from tsc)",
			snapshot: fstest.MapFS{
				"a/package.json":  {Data: append([]byte{0xEF, 0xBB, 0xBF}, []byte(`{"tsconfig":"./custom.json"}`)...)},
				"a/tsconfig.json": {Data: []byte(`{"extends":"."}`)},
				"a/custom.json":   {Data: []byte(`{}`)},
			},
			withhold: []string{"a/custom.json"},
		},
		{
			name: "a field that ends in a slash, outside the roots, still has the directory's tsconfig.json followed",
			snapshot: fstest.MapFS{
				"app/package.json":     {Data: []byte(`{"tsconfig":"../shared/"}`)},
				"app/x.json":           {Data: []byte(`{"extends":"."}`)},
				"app/tsconfig.json":    {Data: []byte(`{"extends":"./x.json"}`)},
				"shared/tsconfig.json": {Data: []byte(`{"extends":"./base.json"}`)},
				"shared/base.json":     {Data: []byte(`{}`)},
			},
			roots:   []string{"app"},
			forward: []string{"shared/tsconfig.json", "shared/base.json"},
		},
		{
			name: "a name ending in .json is that file before that name with .json added, when both are there",
			snapshot: fstest.MapFS{
				"a/package.json":   {Data: []byte(`{"tsconfig":"./both.json"}`)},
				"a/x.json":         {Data: []byte(`{"extends":"."}`)},
				"a/tsconfig.json":  {Data: []byte(`{"extends":"./x.json"}`)},
				"a/both.json":      {Data: []byte(`{}`)},
				"a/both.json.json": {Data: []byte(`{}`)},
			},
			forward:  []string{"a/both.json"},
			withhold: []string{"a/both.json.json"},
		},
		{
			name: "a backslash in the field is a separator",
			snapshot: fstest.MapFS{
				"a/package.json":  {Data: []byte(`{"tsconfig":".\\custom.json"}`)},
				"a/tsconfig.json": {Data: []byte(`{"extends":"."}`)},
				"a/custom.json":   {Data: []byte(`{}`)},
			},
			forward: []string{"a/custom.json"},
		},
		{
			name: "an extends of \".\" in a directory with no tsconfig.json and no field forwards nothing",
			snapshot: fstest.MapFS{
				"b/x.json":      {Data: []byte(`{"extends":"."}`)},
				"tsconfig.json": {Data: []byte(`{"extends":"./b/x.json"}`)},
			},
			forward:  []string{"b/x.json"},
			withhold: []string{"b/tsconfig.json"},
		},
		{
			name: "a package.json exactly at the size the collector reads is read, and one byte over is not",
			snapshot: fstest.MapFS{
				"a/package.json":  {Data: paddedManifest(`{"tsconfig":"./custom.json"}`, maxTSSidecarExtendsConfigBytes)},
				"a/tsconfig.json": {Data: []byte(`{"extends":"."}`)},
				"a/custom.json":   {Data: []byte(`{}`)},
				"b/package.json":  {Data: paddedManifest(`{"tsconfig":"./custom.json"}`, maxTSSidecarExtendsConfigBytes+1)},
				"b/tsconfig.json": {Data: []byte(`{"extends":"."}`)},
				"b/custom.json":   {Data: []byte(`{}`)},
			},
			forward:  []string{"a/custom.json"},
			withhold: []string{"b/custom.json"},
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

// paddedManifest is manifest followed by spaces to exactly size bytes, which is still one JSON document.
func paddedManifest(manifest string, size int) []byte {
	return append([]byte(manifest), bytes.Repeat([]byte(" "), size-len(manifest))...)
}

func TestForwardedExtendsTargetsNeverFollowsADirectoryFormFromUnderNodeModules(t *testing.T) {
	snapshot := fstest.MapFS{
		"node_modules/pkg/x.json":          {Data: []byte(`{"extends":"."}`)},
		"node_modules/pkg/tsconfig.json":   {Data: []byte(`{}`)},
		"node_modules/pkg/package.json":    {Data: []byte(`{"tsconfig":"./custom.json"}`)},
		"node_modules/pkg/custom.json":     {Data: []byte(`{}`)},
		"node_modules/p/tsconfig.json":     {Data: []byte(`{}`)},
		"node_modules/p/tsconfig.app.json": {Data: []byte(`{"extends":"."}`)},
	}

	if targets := ForwardedExtendsTargets(snapshot, []string{"node_modules/pkg/x.json", "node_modules/p/tsconfig.app.json"}); len(targets) != 0 {
		t.Errorf("ForwardedExtendsTargets followed an extends of \".\" under node_modules: %v", targets)
	}
}
