package conformance

import (
	"os"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const casesRoot = "testdata/cases"

var _ = Describe("pkg/doctor against its conformance cases", func() {
	names, err := caseNames(casesRoot)

	It("finds the committed cases, so an empty or unreadable suite never reads as a pass", func() {
		Expect(err).NotTo(HaveOccurred())
		Expect(names).NotTo(BeEmpty())
	})

	linksSupported, probeErr := canCreateSymlinks(os.TempDir())

	It("can tell whether this platform creates symbolic links", func() {
		Expect(probeErr).NotTo(HaveOccurred())
	})
	for _, name := range names {
		It("passes case "+name, func() {
			options := runnerOptions{linksSupported: linksSupported, nonUTF8Names: nonUTF8NamesHere(), posixNames: posixNamesHere(), tempDir: GinkgoT().TempDir}
			result := runCase(casePath(casesRoot, name), options)

			if len(result.failures) > 0 {
				Fail(strings.Join(result.failures, "\n\n"))
			}
			if len(result.stagesUnsupported) > 0 {
				Skip("unsupported on this platform, whose file system cannot hold a name the case declares: " + result.stagesUnsupported[0])
			}
			if len(result.stagesSkipped) > 0 {
				Skip("skipped stages: " + result.stagesSkipped[0])
			}
		})
	}

	It("is conformant: every case ran in every stage it needs on this platform", func() {
		Expect(nonConformance(casesRoot, linksSupported)).To(BeEmpty())
	})
})
