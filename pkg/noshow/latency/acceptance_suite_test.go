// Package latency_test holds what keeps noshow fast enough for a hook: the budgets of its calls, how many times each may
// allocate, and the benchmarks. It is a package of its own so that the timed process holds nothing but the calls it times,
// as a hook's does.
package latency_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestNoshowLatencyAcceptance(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "pkg/noshow latency acceptance suite")
}
