package doctor_test

import (
	"fmt"
	"math/rand/v2"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("The files that doctor takes Claude Code to load, in many small repositories (Claude Code 2.1.358; #1427)", func() {
	It("are those that its sessions load, each gone through by itself", func() {
		random := rand.New(rand.NewPCG(1427, 28))
		for range 3000 {
			model := randomSessionModel(random)

			_, loaded := doctor.RunHearingLoads(doctor.Input{FS: model.tree(), Limits: doctor.Limits{MaxEdges: 1000}})

			Expect(loaded).To(Equal(append([]string{}, model.sessions()...)), fmt.Sprint(model.files))
		}
	})
})
