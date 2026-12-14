package validationtasks

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// oldestCloudContainerMise is the oldest mise a Claude Code cloud container
// ships (they carry 2026.11.15 and 2026.12.0). A min_version above it makes
// every `mise run` in such a container fail until mise is upgraded by hand.
const oldestCloudContainerMise = "2026.11.15"

// calverAtLeast reports whether a >= b for YYYY.M.PATCH versions.
func calverAtLeast(a, b string) bool {
	pa, pb := calverParts(a), calverParts(b)
	for i := range pa {
		if pa[i] != pb[i] {
			return pa[i] > pb[i]
		}
	}
	return true
}

func calverParts(v string) [3]int {
	fields := strings.Split(v, ".")
	Expect(fields).To(HaveLen(3), "version %q must be YYYY.M.PATCH", v)
	var out [3]int
	for i, f := range fields {
		n, err := strconv.Atoi(f)
		Expect(err).NotTo(HaveOccurred(), "version %q field %q", v, f)
		out[i] = n
	}
	return out
}

var _ = Describe("mise.toml min_version", func() {
	When("a Claude Code cloud container runs a mise task", func() {
		It("does not require a mise newer than the one the container ships", func() {
			raw, err := os.ReadFile(filepath.Join("..", "..", "mise.toml"))
			Expect(err).NotTo(HaveOccurred())
			minVersion := miseTomlMinVersion(string(raw))
			Expect(minVersion).NotTo(BeEmpty())

			Expect(calverAtLeast(oldestCloudContainerMise, minVersion)).To(BeTrue(),
				fmt.Sprintf("min_version %s is newer than cloud-container mise %s, so `mise run` fails there before the SessionStart hook can help",
					minVersion, oldestCloudContainerMise))
		})
	})
})

var _ = DescribeTable("calverAtLeast",
	func(a, b string, want bool) {
		Expect(calverAtLeast(a, b)).To(Equal(want))
	},
	Entry("patch below the floor", "2026.9.4", "2026.9.5", false),
	Entry("two-digit month above a one-digit month", "2026.10.0", "2026.9.5", true),
	Entry("later year above an earlier year", "2027.1.0", "2026.12.7", true),
	Entry("equal versions", "2026.9.5", "2026.9.5", true),
)
