package doctor

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
)

// invalidInputText is ErrInvalidInput's text, which every reason starts with.
const invalidInputText = "doctor: invalid input"

// Each error below is ErrInvalidInput with one reason from a fixed set. Its text is a constant, so no host path, panic
// value or FS error text can reach the error Run returns (consensus panel Q18b).
var (
	errNilFS          = fmt.Errorf("%w: FS is nil", ErrInvalidInput)
	errScopedRun      = fmt.Errorf("%w: scoped runs (Paths) are not supported yet", ErrInvalidInput)
	errIgnoreSettings = fmt.Errorf("%w: invalid ignore settings", ErrInvalidInput)
	errNegativeLimit  = fmt.Errorf("%w: a limit is negative", ErrInvalidInput)
	errRootInvalid    = fmt.Errorf("%w: FS calls its root invalid", ErrInvalidInput)
	errFSPanicked     = fmt.Errorf("%w: FS panicked", ErrInvalidInput)
	errMatcherPanic   = fmt.Errorf("%w: ignore matcher panicked", ErrInvalidInput)
)

// invalidInputReasons are the only reasons Run gives with ErrInvalidInput.
var invalidInputReasons = []error{
	errNilFS, errScopedRun, errIgnoreSettings, errNegativeLimit, errRootInvalid, errFSPanicked, errMatcherPanic,
}

// ruleRefusal is ErrInvalidInput for a custom rule Run cannot run, naming the rule by its index in Input.Rules, which is
// neither host data nor caller text, so a caller with many rules can find it (consensus panel round 17, Q4). Run
// returns it as it is, before the walk, so it never passes through publicError.
type ruleRefusal struct{ reason string }

func (e *ruleRefusal) Error() string { return invalidInputText + ": " + e.reason }

func (e *ruleRefusal) Is(target error) bool { return target == ErrInvalidInput }

func ruleAt(index int) string { return "Input.Rules[" + strconv.Itoa(index) + "]" }

func errNilRule(index int) error { return &ruleRefusal{ruleAt(index) + " is nil"} }

func errRuleID(index int) error {
	return &ruleRefusal{ruleAt(index) + ": its id is not namespace/name"}
}

func errRuleNamespace(index int) error {
	return &ruleRefusal{ruleAt(index) + ": its id is in the doctor namespace"}
}

func errRuleDuplicate(first, second int) error {
	return &ruleRefusal{ruleAt(first) + " and " + ruleAt(second) + " have one id"}
}

func errRulePanicked(index int, method string) error {
	return &ruleRefusal{ruleAt(index) + " panicked in " + method}
}

// publicError is the error Run returns for err, which fromContext marks as the context's own: nil, the context's
// error as it is, ErrInvalidInput with one of its fixed reasons, or else plain ErrInvalidInput, so whatever an FS
// carries never reaches the caller. It never compares the context's error, which may be of a type == cannot compare
// (review round 7, R7-L2).
func publicError(err error, fromContext bool) error {
	switch {
	case err == nil || fromContext:
		return err
	case slices.Contains(invalidInputReasons, err):
		return err
	}
	return ErrInvalidInput
}

// isInvalidInput reports an error that ends a run with no report.
func isInvalidInput(err error) bool {
	return errors.Is(err, ErrInvalidInput)
}
