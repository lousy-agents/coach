package releasetests

import (
	"os"
	"os/exec"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const requireNodeVariable = "COACH_NPM_RELEASE_ACCEPTANCE"

func TestNpmReleaseAcceptance(t *testing.T) {
	if os.Getenv(requireNodeVariable) == "" {
		t.Skip("needs Node, npm and the local registry; `mise run npm-release-acceptance` runs these specs, and fails when one is missing")
	}
	RegisterFailHandler(Fail)
	RunSpecs(t, "npm release acceptance suite")
}

var _ = BeforeSuite(func() {
	for _, tool := range []string{"node", "npm"} {
		_, err := exec.LookPath(tool)
		Expect(err).NotTo(HaveOccurred(), "these specs need %s", tool)
	}
	Expect("../installtests/tools/node_modules/verdaccio").To(BeADirectory(), "`mise run npm-install-tools` installs the local registry")
})
