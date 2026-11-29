package projectmodel

import (
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

// reportedPackageErrors is the errors of p worth reporting. When go list prints a package's compile output as one
// aggregate error ("# pkg ...") and the type checker reports the same errors one by one, the aggregate repeats them, so
// the failure would be reported twice; the aggregate is dropped when the individual errors are there.
func reportedPackageErrors(p *packages.Package) []packages.Error {
	if !slices.ContainsFunc(p.Errors, isIndividualPackageError) {
		return p.Errors
	}
	return slices.DeleteFunc(slices.Clone(p.Errors), isCompileOutputAggregate)
}

func isIndividualPackageError(e packages.Error) bool {
	return e.Kind == packages.TypeError || e.Kind == packages.ParseError
}

func isCompileOutputAggregate(e packages.Error) bool {
	return e.Kind == packages.ListError && strings.HasPrefix(e.Msg, "# ")
}
