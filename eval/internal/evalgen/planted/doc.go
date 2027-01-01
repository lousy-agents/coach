// Package planted puts one known problem into a Go file tree and says where it is, for the review study
// (docs/evaluation/review-study/design.md, sections 5 and 6).
//
// A class adds a small piece of code in two versions that differ only in the problem. The shapes come from the
// published rule text in docs/cli-codesignal.md, never from what Coach reports. The package judges nothing: it sits in
// the generation ring, which may not import detection, so evalharness proves each problem.
package planted
