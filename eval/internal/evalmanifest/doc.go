// Package evalmanifest is the schema of a fixture manifest's rows and the
// validation of it (docs/evaluation/agentic-eval-design.md section 11, issue
// #782). A row says what Coach is expected to report, or not to report, at one
// place; the row kinds are fire, must_not_fire, known_miss and contested.
//
// The package reads no coach output and imports nothing of coach's own, so an
// expectation cannot be derived from what Coach says (design section 6, item 5).
package evalmanifest
