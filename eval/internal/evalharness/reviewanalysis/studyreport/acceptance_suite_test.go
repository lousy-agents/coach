package studyreport_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestStudyReportAcceptance(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "studyreport acceptance suite")
}
