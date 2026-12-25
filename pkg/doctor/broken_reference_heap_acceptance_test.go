//go:build !race

package doctor_test

import (
	"context"
	"fmt"
	"runtime"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The race detector changes what the heap holds, so this row runs without it, as CI's distro-git job does.
var _ = Describe("The heap a run holds when its checks end (panel round 20, Q1)", Serial, func() {
	It("stays far below what remembering every path tried would take, for long links that hundreds of links lead to", func() {
		tree := fstest.MapFS{"shared.md": file(longLinks(250, 3_800))}
		for i := range 800 {
			tree[fmt.Sprintf("f%d/AGENTS.md", i)] = link("../shared.md")
		}
		var before runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)

		_, held, err := doctor.RunMeasuringHeld(context.Background(), doctor.Input{FS: tree})

		Expect(err).NotTo(HaveOccurred())
		Expect(held - min(held, before.HeapAlloc)).To(BeNumerically("<", 128<<20))
	})
})
