package reviewrun_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/format"
)

func TestReviewRunAcceptance(t *testing.T) {
	RegisterFailHandler(Fail)
	format.MaxLength = 700
	RunSpecs(t, "eval/internal/evalharness/reviewrun acceptance suite")
}
