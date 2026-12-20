package doctor_test

import (
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// processVariables are the environment variables a library with an implicit dependency on the machine would read.
var processVariables = []string{"HOME", "XDG_CONFIG_HOME", "GIT_CONFIG_GLOBAL", "GIT_CONFIG_SYSTEM", "GIT_DIR"}

// setProcessContext points processVariables and the working directory at dir for the rest of the spec, so a
// library that read any of them would see a different machine.
func setProcessContext(dir string) {
	for _, name := range processVariables {
		previous, had := os.LookupEnv(name)
		Expect(os.Setenv(name, dir)).To(Succeed())
		DeferCleanup(restoreVariable, name, previous, had)
	}
	previousDir, err := os.Getwd()
	Expect(err).NotTo(HaveOccurred())
	Expect(os.Chdir(dir)).To(Succeed())
	DeferCleanup(os.Chdir, previousDir)
}

func restoreVariable(name, previous string, had bool) error {
	if had {
		return os.Setenv(name, previous)
	}
	return os.Unsetenv(name)
}
