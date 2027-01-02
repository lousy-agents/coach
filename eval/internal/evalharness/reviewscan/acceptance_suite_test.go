package reviewscan_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestReviewScanAcceptance(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "reviewscan acceptance suite")
}
