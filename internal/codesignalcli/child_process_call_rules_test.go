package codesignalcli

import (
	"fmt"
)

func problemsOf(found processCall, file string) []string {
	where := fmt.Sprintf("%s: %s in %s", file, found.callee, found.inside.Name.Name)
	switch found.callee {
	case "subprocess.Probe":
		return []string{where + " runs a probe in the scan's directory and environment: use ProbeAt with a directory of its own"}
	case "subprocess.ProbeAt":
		return probeAtProblems(found, where)
	}
	return commandProblems(found, where)
}

func probeAtProblems(found processCall, where string) []string {
	arguments := found.call.Args
	if len(arguments) < 5 {
		return []string{where + " is called with too few arguments to say its directory and environment"}
	}
	var problems []string
	if isEmptyString(arguments[3], found.inside) {
		problems = append(problems, where+" has no working directory of its own")
	}
	if isNil(arguments[4]) {
		problems = append(problems, where+" has no environment of its own")
	}
	return problems
}

func commandProblems(found processCall, where string) []string {
	started := startedCommand(found)
	if started == "" {
		return []string{where + " is not kept in a variable, so its directory and environment are not set here"}
	}
	var problems []string
	if values := assignedField(found.inside, started, "Dir"); len(values) == 0 || anyEmptyString(values, found.inside) {
		problems = append(problems, where+" does not set its working directory to a directory of its own")
	}
	if values := assignedField(found.inside, started, "Env"); len(values) == 0 || anyNil(values) {
		problems = append(problems, where+" does not set its environment")
	}
	return problems
}
