package evalmanifest_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestEvalManifestAcceptance(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "eval/internal/evalmanifest acceptance suite")
}
