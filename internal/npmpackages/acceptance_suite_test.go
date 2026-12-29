package npmpackages_test

import (
	"os"
	"os/exec"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const requireNodeVariable = "COACH_NPM_PACKAGES_ACCEPTANCE"

func TestNpmPackagesAcceptance(t *testing.T) {
	if os.Getenv(requireNodeVariable) == "" {
		t.Skip("needs Node and npm; `mise run npm-packages-acceptance` runs these specs, and fails when either is missing")
	}
	RegisterFailHandler(Fail)
	RunSpecs(t, "npm packages acceptance suite")
}

var _ = BeforeSuite(func() {
	for _, tool := range []string{"node", "npm", "tar", "unzip"} {
		_, err := exec.LookPath(tool)
		Expect(err).NotTo(HaveOccurred(), "these specs need %s", tool)
	}
	released = packRelease("v1.2.3")
	laterRelease = packRelease("v1.2.4")
})
