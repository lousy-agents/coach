package reviewanalysis_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestReviewAnalysisAcceptance(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "reviewanalysis acceptance suite")
}
