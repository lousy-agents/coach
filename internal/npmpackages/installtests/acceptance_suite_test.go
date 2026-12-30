package installtests

import (
	"os"
	"os/exec"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const requireToolsVariable = "COACH_NPM_INSTALL_GUARDS_ACCEPTANCE"

func TestNpmInstallTestsAcceptance(t *testing.T) {
	if os.Getenv(requireToolsVariable) == "" {
		t.Skip("needs Node and the local registry; `mise run npm-install-guards-acceptance` runs these specs, and fails when either is missing")
	}
	RegisterFailHandler(Fail)
	RunSpecs(t, "npm install tests acceptance suite")
}

var _ = BeforeSuite(func() {
	_, err := exec.LookPath("node")
	Expect(err).NotTo(HaveOccurred(), "these specs need node")
	Expect("tools/node_modules/verdaccio").To(BeADirectory(), "`mise run npm-install-tools` installs the local registry")
})
