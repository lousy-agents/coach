package main

import (
	"path/filepath"
	"reflect"
	"time"

	"github.com/lousy-agents/coach/pkg/noshow"
)

func (w wireRequest) accept() (request, *failure) {
	if !filepath.IsAbs(w.Root) {
		return request{}, refused("root is missing or is not an absolute path")
	}
	ignore, failed := w.ignoreInput()
	if failed != nil {
		return request{}, failed
	}
	if negative := negativeLimit(w.Limits); negative != "" {
		return request{}, refused("the limit " + negative + " is negative")
	}
	deadline, err := time.Parse(time.RFC3339, w.Deadline)
	if err != nil {
		return request{}, refused("deadline is missing or is not an RFC 3339 time")
	}
	return request{root: w.Root, ignore: ignore, limits: w.Limits, deadline: deadline}, nil
}

// ignoreInput passes noshow a matcher even for an empty list, since without one noshow reads the repository's own
// .gitignore files. A list that is left out is refused, so a caller that never asked git cannot pass for one whose
// git ignores nothing.
func (w wireRequest) ignoreInput() (noshow.IgnoreInput, *failure) {
	switch {
	case w.DisableIgnore && len(w.Ignored) > 0:
		return noshow.IgnoreInput{}, refused("ignored lists entries and disable_ignore is true")
	case w.DisableIgnore:
		return noshow.IgnoreInput{Disable: true}, nil
	case w.Ignored == nil:
		return noshow.IgnoreInput{}, refused("ignored is missing; send an empty list when git ignores nothing")
	}
	list, failed := newIgnoredList(w.Ignored)
	return noshow.IgnoreInput{Matcher: list}, failed
}

// negativeLimit names the first negative limit, or "".
func negativeLimit(limits noshow.Limits) string {
	value := reflect.ValueOf(limits)
	for i, name := range memberNames(value.Type()) {
		if value.Field(i).Int() < 0 {
			return name
		}
	}
	return ""
}
