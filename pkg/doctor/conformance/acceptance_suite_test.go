// Package conformance holds pkg/doctor's conformance suite: the cases under testdata/cases, which are the
// contract for what a run reports, and the runner that checks the library against them. Everything here is test
// code, so the runner may use the real disk and the library may not.
package conformance

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
)

func TestConformanceAcceptance(t *testing.T) {
	gomega.RegisterFailHandler(Fail)
	RunSpecs(t, "pkg/doctor conformance suite")
}
