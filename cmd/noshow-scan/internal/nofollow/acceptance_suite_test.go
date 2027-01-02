//go:build unix

package nofollow_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestNofollowAcceptance(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "noshow-scan no-follow file system acceptance suite")
}
