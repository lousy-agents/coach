package modelstudy_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestModelStudyAcceptance(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Model study acceptance")
}
