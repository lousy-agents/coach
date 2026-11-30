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

// hiddenMutationAdvice names temporal coupling, which is what a write through a parameter is: callers that read the
// parameter after the call depend on it having run first. The remedy is conditional on filling the parameter not being
// the function's contract, because a decoder or reader writes through its destination by design.
func hiddenMutationAdvice(shape resultShape, param string) string {
	switch shape {
	case resultShapeNone:
		return fmt.Sprintf("Callers that read %s after this call depend on it having run first, and nothing in the signature says so. That is temporal coupling. Return the new value instead, unless filling %s is this function's documented contract.", param, param)
	case resultShapeValue:
		return fmt.Sprintf("This returns a result and also changes %s, so a caller who uses only the result misses the change. That is temporal coupling. Return the change too, or split the function, unless filling %s is the documented contract.", param, param)
	}
	return fmt.Sprintf("Callers that read %s after this call depend on it having run first, and nothing in the code says so. That is temporal coupling. Return the new value instead, unless filling %s is the intended contract.", param, param)
}

// declaredOutParameterAdvice is the advice for a declared out-parameter of a void function: the signature already
// declares the parameter as the output, so the advice asks only for the contract to be machine-checkable.
func declaredOutParameterAdvice(param string) string {
	return fmt.Sprintf("Callers that read %s after this call depend on it having run first. That is temporal coupling. This void function declares %s as its output. If intended, mark the parameters it only reads as readonly so the contract is machine-checkable.", param, param)
}
