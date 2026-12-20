package doctor

import (
	"fmt"
	"slices"
)

// checkMethod is one way a built-in rule finds its findings. The list holds exactly the methods some rule uses
// (AC-8.4).
type checkMethod struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type checkMethodsFile struct {
	CheckMethods []checkMethod `json:"check_methods"`
}

func decodeCheckMethodsFile(name string, body []byte, data specData) (specData, error) {
	var file checkMethodsFile
	if err := decodeStrict(name, body, &file); err != nil {
		return data, err
	}
	err := firstError(
		func() error { return eachUnmet("check_methods", file.CheckMethods, validateCheckMethod) },
		func() error { return requireUnique("check method", file.CheckMethods, checkMethodName) },
	)
	if err != nil {
		return data, fmt.Errorf("%s: %w", name, err)
	}
	data.CheckMethods = file.CheckMethods
	return data, nil
}

func checkMethodName(method checkMethod) string { return method.Name }

func validateCheckMethod(method checkMethod) error {
	return firstUnmet(
		require(checkArgDecoders[method.Name] != nil, "check method %q is not one this version of the library runs",
			method.Name),
		require(!isBlank(method.Description), "check method %q: description is required", method.Name),
	)
}

func (s specData) hasCheckMethod(name string) bool {
	return slices.ContainsFunc(s.CheckMethods, func(m checkMethod) bool { return m.Name == name })
}

// validateCheckMethodsUsed refuses a listed method no rule uses. A rule naming an unlisted method fails when its
// criterion decodes.
func validateCheckMethodsUsed(data specData) error {
	for _, method := range data.CheckMethods {
		used := slices.ContainsFunc(data.Criteria, func(c criterion) bool { return c.CheckMethod == method.Name })
		if !used {
			return fmt.Errorf("%s/check-methods.json: check method %q is unused: no rule in criteria.json uses it",
				specRoot, method.Name)
		}
	}
	return nil
}
