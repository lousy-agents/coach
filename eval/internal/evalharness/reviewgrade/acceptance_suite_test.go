package reviewgrade_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestReviewGradeAcceptance(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "reviewgrade acceptance suite")
}
