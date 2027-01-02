package reviewquality_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestReviewQualityAcceptance(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Review study code quality acceptance")
}
