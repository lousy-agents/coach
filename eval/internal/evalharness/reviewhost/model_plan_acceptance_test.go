package reviewhost_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewhost"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewtasks"
)

var _ = Describe("The second study's committed plan", func() {
	checkout, _ := filepath.Abs(filepath.Join("..", "..", "..", ".."))

	It("states what the runner really uses, and lists the trial's sessions (R70)", func() {
		var printed bytes.Buffer
		Expect(reviewhost.PrintPins(GinkgoT().Context(), checkout, reviewhost.ModelStudy, &printed)).To(Succeed())
		var used struct {
			Pins, Seeds map[string]any
			Order       []string `json:"order_of_blocks"`
		}
		Expect(json.Unmarshal(printed.Bytes(), &used)).To(Succeed())
		data, err := os.ReadFile(filepath.Join(checkout, reviewhost.ModelStudy.Draft))
		Expect(err).NotTo(HaveOccurred())
		var plan struct{ Pins, Seeds map[string]any }
		Expect(json.Unmarshal(data, &plan)).To(Succeed())

		for name, value := range used.Pins {
			Expect(plan.Pins).To(HaveKeyWithValue(name, value))
		}
		Expect(plan.Seeds).To(Equal(used.Seeds))
		Expect(used.Order).To(HaveLen(24))
		Expect(used.Order).To(ContainElement("go-01_sonnet_no-rules.1"))
	})

	It("tries out the tasks that its hash picks, and no others (R70)", func() {
		data, err := os.ReadFile(filepath.Join(checkout, reviewhost.ModelStudy.Draft))
		Expect(err).NotTo(HaveOccurred())
		plan, err := reviewhost.ParseProtocol(data)
		Expect(err).NotTo(HaveOccurred())
		tasks, err := reviewtasks.LoadAll(filepath.Join(checkout, "eval", "fixtures", "review"))
		Expect(err).NotTo(HaveOccurred())
		picked := []string{}
		for _, language := range []string{"go", "typescript"} {
			byHash := map[string]string{}
			for _, task := range tasks {
				if task.Language == language && task.HasProblems && task.Phase == "confirmatory" {
					byHash[fmt.Sprintf("%x", sha256.Sum256([]byte("coach-hook-two-models-trial-1/"+task.ID)))] = task.ID
				}
			}
			hashes := []string{}
			for hash := range byHash {
				hashes = append(hashes, hash)
			}
			slices.Sort(hashes)
			for _, hash := range hashes[:4] {
				picked = append(picked, byHash[hash])
			}
		}
		Expect(plan.Trial.Tasks).To(ConsistOf(picked))
	})
})
