package recordedblocks_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestRecordedBlocksAcceptance(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "recordedblocks acceptance suite")
}
