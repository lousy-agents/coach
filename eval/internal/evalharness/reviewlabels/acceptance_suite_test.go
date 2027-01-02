package reviewlabels_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestReviewLabelsAcceptance(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "reviewlabels acceptance suite")
}
