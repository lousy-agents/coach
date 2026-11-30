package semantics

import "fmt"

// resultShape is what the function that holds a write through a parameter returns, which decides what the advice says
// about the write: it is the function's only effect, or it comes with a value the caller can use without seeing it.
type resultShape int

const (
	// resultShapeUndeclared is a function whose result is not written down, which a TypeScript function need not do
	// and which is never inferred.
	resultShapeUndeclared resultShape = iota
	// resultShapeNone is no result, or only errors in Go, and a declared void in TypeScript.
	resultShapeNone
	// resultShapeValue is any other result.
	resultShapeValue
)

// hiddenMutationAdvice names temporal coupling, which is what a write through a parameter is: the caller's later reads
// of the parameter depend on the call having happened, and nothing in the code says so. It says what to do about it
// for the shape of the function, and changes nothing a fingerprint hashes.
func hiddenMutationAdvice(shape resultShape, param string) string {
	switch shape {
	case resultShapeNone:
		return fmt.Sprintf("The caller's later reads of %s depend on this call having happened, and nothing in the code says so. That is temporal coupling. Return the new value so the order is carried by the data.", param)
	case resultShapeValue:
		return fmt.Sprintf("This returns a value and also changes %s, so a caller who uses only the result will not see the change. That is temporal coupling. Return both, or split the function.", param)
	}
	return fmt.Sprintf("The caller's later reads of %s depend on this call having happened, and nothing in the code says so. That is temporal coupling. Return the new value, or split the function, so the order is carried by the data.", param)
}

// declaredOutParameterAdvice is the advice for a declared out-parameter of a void function: the signature already says
// the parameter is an output, so the advice does not tell the caller to return a value the function may not return.
func declaredOutParameterAdvice(param string) string {
	return fmt.Sprintf("This parameter is a declared out-parameter: the function returns void, so the caller reads its result through the parameter. If that is intended, mark the parameters the function only reads as readonly so the contract is machine-checkable. That is temporal coupling: the caller's later reads of %s depend on this call having happened.", param)
}
