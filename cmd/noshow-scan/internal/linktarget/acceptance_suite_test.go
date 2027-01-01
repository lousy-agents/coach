package linktarget_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestLinktargetAcceptance(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "noshow-scan link target acceptance suite")
}
