package latency_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	acceptedSlowdownsFile = "accepted-slowdowns.json"
	// reasonToFill is in the entry that a failure prints.
	reasonToFill = "#<issue>: <what the time buys>"
	// mostAccepted keeps an entry from switching the comparison off for its call.
	mostAccepted = 10
)

// acceptedSlowdown lets a change make one call slower than slowdownLimit allows, up to Times the commit before.
type acceptedSlowdown struct {
	Call   string  `json:"call"`
	Times  float64 `json:"times"`
	Reason string  `json:"reason"`
}

// readAcceptedSlowdowns gives none for a commit that has no such file yet.
func readAcceptedSlowdowns(path string) ([]acceptedSlowdown, error) {
	text, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return parseAcceptedSlowdowns(text)
}

func parseAcceptedSlowdowns(text []byte) ([]acceptedSlowdown, error) {
	decoder := json.NewDecoder(bytes.NewReader(text))
	decoder.DisallowUnknownFields()
	var accepted []acceptedSlowdown
	if err := decoder.Decode(&accepted); err != nil {
		return nil, fmt.Errorf("%s: %w", acceptedSlowdownsFile, err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: more than one JSON value", acceptedSlowdownsFile)
	}
	return accepted, nil
}

// problemsWith says what is wrong with each entry that could not do what its author wants.
func problemsWith(accepted []acceptedSlowdown, calls []timedCall) []string {
	var problems []string
	seen := map[string]bool{}
	for _, a := range accepted {
		if !slices.ContainsFunc(calls, func(c timedCall) bool { return c.name == a.Call }) {
			problems = append(problems, fmt.Sprintf("%q is not a call that is timed", a.Call))
		}
		if a.Times <= slowdownLimit {
			problems = append(problems, fmt.Sprintf("%q: times is %v and has to be more than %v, which every change may take", a.Call, a.Times, slowdownLimit))
		}
		if a.Times > mostAccepted {
			problems = append(problems, fmt.Sprintf("%q: times is %v and may be at most %v", a.Call, a.Times, mostAccepted))
		}
		if a.Reason == reasonToFill {
			problems = append(problems, fmt.Sprintf("%q still has the placeholder for its reason", a.Call))
		}
		if strings.TrimSpace(a.Reason) == "" {
			problems = append(problems, fmt.Sprintf("%q has no reason", a.Call))
		}
		if seen[a.Call] {
			problems = append(problems, fmt.Sprintf("%q has two entries: replace the earlier one", a.Call))
		}
		seen[a.Call] = true
	}
	return problems
}

// newlyAccepted is what head accepts and the commit before it did not. An entry is thereby used up once it is merged, and
// cannot let the next change through, even when someone corrects its reason.
func newlyAccepted(head, base []acceptedSlowdown) []acceptedSlowdown {
	return slices.DeleteFunc(slices.Clone(head), func(a acceptedSlowdown) bool {
		return slices.ContainsFunc(base, func(b acceptedSlowdown) bool { return a.Call == b.Call && a.Times == b.Times })
	})
}

// acceptedOnlyIn reads both commits' files, in their folders of this package.
func acceptedOnlyIn(head, base string) ([]acceptedSlowdown, error) {
	onHead, headErr := readAcceptedSlowdowns(filepath.Join(head, acceptedSlowdownsFile))
	onBase, baseErr := readAcceptedSlowdowns(filepath.Join(base, acceptedSlowdownsFile))
	return newlyAccepted(onHead, onBase), errors.Join(headErr, baseErr)
}
