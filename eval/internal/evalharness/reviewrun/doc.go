// Package reviewrun runs one block of the review study: the author sessions of a task and the arms that continue them,
// each as a raw record (docs/evaluation/review-study/design.md, sections 3, 4 and 7). It reaches the agent only
// through a Sandbox, so stand-ins can take the place of both the containers and the model.
package reviewrun
