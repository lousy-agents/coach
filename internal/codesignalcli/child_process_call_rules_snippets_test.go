package codesignalcli

import (
	"strings"
	"testing"
)

// The rules of the inventory are held to the shapes of call that they exist for, as source text, so that a rule that stops
// seeing one of them fails here and not silently.
func TestTheInventoryOfProcessCallsSeesWhatItIsFor(t *testing.T) {
	cases := map[string]struct {
		body     string
		problems int
	}{
		"a probe with the scan's directory":               {`func f() { subprocess.Probe(ctx, 1, 2, "node") }`, 1},
		"a probe at an empty literal directory":           {`func f(env []string) { subprocess.ProbeAt(ctx, 1, 2, "", env, "node") }`, 1},
		"a probe at a variable that may be empty":         {`func f(env []string) { dir := ""; if x { dir = "a" }; subprocess.ProbeAt(ctx, 1, 2, dir, env, "node") }`, 1},
		"a probe with no environment":                     {`func f(dir string) { subprocess.ProbeAt(ctx, 1, 2, dir, nil, "node") }`, 1},
		"a probe at a directory and an environment":       {`func f(dir string, env []string) { subprocess.ProbeAt(ctx, 1, 2, dir, env, "node") }`, 0},
		"a command with neither":                          {`func f() { c := exec.Command("x"); _ = c }`, 2},
		"a command with only a directory":                 {`func f(d string) { c := exec.Command("x"); c.Dir = d }`, 1},
		"a command with only an environment":              {`func f(e []string) { c := exec.Command("x"); c.Env = e }`, 1},
		"a command with an empty directory":               {`func f(e []string) { c := exec.Command("x"); c.Dir = ""; c.Env = e }`, 1},
		"a command with an empty directory in a variable": {`func f(e []string) { d := ""; c := exec.Command("x"); c.Dir = d; c.Env = e }`, 1},
		"a command with a nil environment":                {`func f(d string) { c := exec.Command("x"); c.Dir = d; c.Env = nil }`, 1},
		"a command that is not kept":                      {`func f() { exec.Command("x").Run() }`, 1},
		"a command with a directory and an environment":   {`func f(d string, e []string) { c := exec.CommandContext(ctx, "x"); c.Dir = d; c.Env = e }`, 0},
	}
	for name, c := range cases {
		source := "package p\n" + c.body + "\n"
		var problems []string
		for _, found := range processCallsOfSource(t, "p.go", []byte(source)) {
			problems = append(problems, problemsOf(found, "p.go")...)
		}
		if len(problems) != c.problems {
			t.Errorf("%s: %d problems, want %d (%s): %v", name, len(problems), c.problems, strings.TrimSpace(c.body), problems)
		}
	}
}

func TestAProbeWithNoDirectoryIsToldToTakeOne(t *testing.T) {
	for _, found := range processCallsOfSource(t, "p.go", []byte(`package p
func f() { subprocess.Probe(ctx, 1, 2, "node") }
`)) {
		if problems := problemsOf(found, "p.go"); len(problems) != 1 || !strings.Contains(problems[0], "use ProbeAt with a directory of its own") {
			t.Errorf("problems = %v, want the one that names ProbeAt", problems)
		}
	}
}
