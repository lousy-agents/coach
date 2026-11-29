package projectmodel

import "testing"

func TestStripTempDirLeavesPathsInTheRepository(t *testing.T) {
	const temp = "/tmp/projectmodel-callgraph-123"
	for name, tc := range map[string]struct{ message, want string }{
		"a file with a position":                            {temp + "/pkg/service/s.go:4:2: undefined: x", "pkg/service/s.go:4:2: undefined: x"},
		"a file of a nested module":                         {temp + "/b/pkg/s.go:1:1: y", "b/pkg/s.go:1:1: y"},
		"the directory alone":                               {"directory " + temp + " is not a module", "directory  is not a module"},
		"the directory before a colon":                      {temp + ": no Go files", ": no Go files"},
		"two files":                                         {temp + "/a.go:1:1: x\n" + temp + "/b.go:2:2: y", "a.go:1:1: x\nb.go:2:2: y"},
		"a message with neither":                            {"undefined: x", "undefined: x"},
		"a path that only shares the start":                 {temp + "-other/a.go:1:1: z", temp + "-other/a.go:1:1: z"},
		"a sibling whose name goes on with digits":          {temp + "4/a.go:1:1: z", temp + "4/a.go:1:1: z"},
		"a sibling whose name goes on with a dot":           {temp + ".old/a.go:1:1: z", temp + ".old/a.go:1:1: z"},
		"a sibling whose name goes on with an underscore":   {temp + "_b/a.go:1:1: z", temp + "_b/a.go:1:1: z"},
		"a sibling whose name goes on with a lower letter":  {temp + "x/a.go:1:1: z", temp + "x/a.go:1:1: z"},
		"a sibling whose name goes on with an upper letter": {temp + "X/a.go:1:1: z", temp + "X/a.go:1:1: z"},
		"a path outside the temporary directory":            {"/usr/local/go/src/x.go:3:1: y", "/usr/local/go/src/x.go:3:1: y"},
		"the directory in quotes":                           {`directory "` + temp + `" is not a module`, `directory "" is not a module`},
		"the directory at the end of the message":           {"cannot load " + temp, "cannot load "},
		"the directory at the end of a line":                {temp + "\nnext", "\nnext"},
		"a sibling and then the directory itself":           {temp + "-other/a.go:1:1: z\n" + temp + "/b.go:2:2: y", temp + "-other/a.go:1:1: z\nb.go:2:2: y"},
	} {
		if got := stripTempDir(tc.message, temp); got != tc.want {
			t.Errorf("%s: stripTempDir(%q) = %q, want %q", name, tc.message, got, tc.want)
		}
	}
}

func TestStripTempDirOfAUnixTemporaryDirectoryKeepsBackslashes(t *testing.T) {
	const temp = "/tmp/projectmodel-callgraph-123"
	for name, tc := range map[string]struct{ message, want string }{
		"a backslash in a file name":            {temp + `/pkg/a\b.go:1:1: z`, `pkg/a\b.go:1:1: z`},
		"a backslash right after the directory": {temp + `\pkg\s.go:1:1: z`, `\pkg\s.go:1:1: z`},
	} {
		if got := stripTempDir(tc.message, temp); got != tc.want {
			t.Errorf("%s: stripTempDir(%q) = %q, want %q", name, tc.message, got, tc.want)
		}
	}
}

func TestStripTempDirOfAWindowsTemporaryDirectory(t *testing.T) {
	const temp = `C:\Temp\projectmodel-callgraph-123`
	for name, tc := range map[string]struct{ message, want string }{
		"a file with a position":                    {temp + `\pkg\service\s.go:4:2: undefined: x`, "pkg/service/s.go:4:2: undefined: x"},
		"a file of a nested module":                 {temp + `\b\pkg\s.go:1:1: y`, "b/pkg/s.go:1:1: y"},
		"a file named with a slash after the drive": {temp + `/pkg/s.go:1:1: x`, "pkg/s.go:1:1: x"},
		"two files":                              {temp + `\a.go:1:1: x` + "\n" + temp + `\b\c.go:2:2: y`, "a.go:1:1: x\nb/c.go:2:2: y"},
		"a backslash in the text after the file": {temp + `\a.go:1:1: cannot use C:\other\x`, `a.go:1:1: cannot use C:\other\x`},
		"a sibling that only starts like it":     {temp + `-other\a.go:1:1: z`, temp + `-other\a.go:1:1: z`},
		"a path ended by a tab":                  {temp + "\\pkg\\s.go\tsub\\dir", "pkg/s.go\tsub\\dir"},
		"a path ended by a space":                {temp + `\pkg is at D\x and is bad`, `pkg is at D\x and is bad`},
		"a path ended by a colon":                {temp + `\a.go:C\x`, `a.go:C\x`},
		"a path ended by a line feed":            {temp + "\\pkg\\x\nC\\y", "pkg/x\nC\\y"},
		"a path ended by a carriage return":      {temp + "\\pkg\\x\rC\\y", "pkg/x\rC\\y"},
		"the directory alone":                    {"directory " + temp + " is not a module", "directory  is not a module"},
		"a path outside the temporary directory": {`C:\Go\src\x.go:3:1: y`, `C:\Go\src\x.go:3:1: y`},
	} {
		if got := stripTempDir(tc.message, temp); got != tc.want {
			t.Errorf("%s: stripTempDir(%q) = %q, want %q", name, tc.message, got, tc.want)
		}
	}
}
