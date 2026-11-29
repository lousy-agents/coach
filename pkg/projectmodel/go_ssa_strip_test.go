package projectmodel

import "testing"

func TestStripTempDirLeavesPathsInTheRepository(t *testing.T) {
	const temp = "/tmp/projectmodel-callgraph-123"
	for name, tc := range map[string]struct{ message, want string }{
		"a file with a position":            {temp + "/pkg/service/s.go:4:2: undefined: x", "pkg/service/s.go:4:2: undefined: x"},
		"a file of a nested module":         {temp + "/b/pkg/s.go:1:1: y", "b/pkg/s.go:1:1: y"},
		"the directory alone":               {"directory " + temp + " is not a module", "directory  is not a module"},
		"the directory before a colon":      {temp + ": no Go files", ": no Go files"},
		"two files":                         {temp + "/a.go:1:1: x\n" + temp + "/b.go:2:2: y", "a.go:1:1: x\nb.go:2:2: y"},
		"a message with neither":            {"undefined: x", "undefined: x"},
		"a path that only shares the start": {temp + "-other/a.go:1:1: z", "-other/a.go:1:1: z"},
	} {
		if got := stripTempDir(tc.message, temp); got != tc.want {
			t.Errorf("%s: stripTempDir(%q) = %q, want %q", name, tc.message, got, tc.want)
		}
	}
}
