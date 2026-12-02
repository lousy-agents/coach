package tstoolchain

import "github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"

// ProjectRefusal is a compiler of the project's own that Coach did not run, and why. It is said wherever the scan went on with a
// compiler of another origin, so that falling through to mise is never silent.
type ProjectRefusal struct {
	// Path is the repository path of the link that was refused.
	Path string
	// Cause is why: RefusalLeavesRepository.
	Cause string
}

// RefusalNotPublished is a compiler that is not the published package.
const RefusalNotPublished = projectreadiness.RefusalCauseNotPublishedPackage

// RefusalLeavesRepository is a link that leads outside the repository.
const RefusalLeavesRepository = projectreadiness.RefusalCauseLeavesRepository

// Sentence is the refusal in words.
func (r ProjectRefusal) Sentence() string {
	return projectreadiness.RefusalSentence(escapedValue(r.Path), r.Cause)
}

func refusalsOf(refusals []ProjectRefusal) []projectreadiness.Refusal {
	converted := make([]projectreadiness.Refusal, 0, len(refusals))
	for _, refusal := range refusals {
		converted = append(converted, projectreadiness.Refusal{Path: refusal.Path, Cause: refusal.Cause})
	}
	return converted
}
