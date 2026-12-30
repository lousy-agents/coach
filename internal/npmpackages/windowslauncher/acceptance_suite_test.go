//go:build windows

package windowslauncher_test

import (
	"os"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const packagesVariable = "COACH_NPM_TEST_PACKAGES"

func TestWindowsLauncherAcceptance(t *testing.T) {
	if os.Getenv(packagesVariable) == "" {
		t.Skip(packagesVariable + " names no folder of packed npm packages; `mise run npm-windows-launcher-acceptance` fails without it")
	}
	RegisterFailHandler(Fail)
	RunSpecs(t, "Windows launcher acceptance suite")
}
