// Package reviewsandbox runs the review study's agents in Docker containers that reach nothing but their own files and
// Anthropic's API (docs/evaluation/review-study/host-and-release.md). It also builds the two images from pinned files,
// and offers a scripted stand-in for the model.
package reviewsandbox
