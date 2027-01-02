package deadline_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestDeadlineAcceptance(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "noshow-scan deadline acceptance suite")
}
