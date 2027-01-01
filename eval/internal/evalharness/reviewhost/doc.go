// Package reviewhost runs the review study unattended on the owner's computer: it checks the computer, runs the pilot,
// waits for the frozen protocol, runs the confirmatory blocks and publishes the records
// (docs/evaluation/review-study/host-and-release.md). Everything it runs is fixed when it starts. What it fetches
// later, the protocol, is data.
package reviewhost
