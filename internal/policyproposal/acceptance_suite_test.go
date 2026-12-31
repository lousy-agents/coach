package policyproposal_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestPolicyProposalAcceptance(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "policyproposal acceptance suite")
}
