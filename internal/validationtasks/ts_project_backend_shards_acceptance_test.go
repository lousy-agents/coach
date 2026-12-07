package validationtasks

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var tsProjectBackendShards = []string{
	"ts-project-backend-shard-layer",
	"ts-project-backend-shard-project",
	"ts-project-backend-shard-rest",
}

// shardCommand returns the `run` line of a shard task.
func shardCommand(toml, shard string) string {
	for line := range strings.SplitSeq(taskBody(toml, shard), "\n") {
		if command, found := strings.CutPrefix(line, "run = "); found {
			return strings.Trim(command, `"`)
		}
	}
	return ""
}

var _ = Describe("the ts-project-backend acceptance run is split into parallel shards so no single serial process sets the leg's wall time", func() {
	var toml string

	BeforeEach(func() {
		toml = readRepoText("mise.toml")
	})

	It("is an aggregator that depends on every shard and runs nothing itself, so both CI legs keep calling one task", func() {
		body := taskBody(toml, "ts-project-backend-acceptance")
		for _, shard := range tsProjectBackendShards {
			Expect(body).To(ContainSubstring(`"`+shard+`"`), "a shard the aggregator does not depend on never runs")
		}
		Expect(body).NotTo(MatchRegexp(`(?m)^run\s*=`), "an own run step would execute after the shards instead of beside them")
	})

	It("gives every shard the same run selection, so a shard cannot quietly widen or lose the labelled set", func() {
		for _, shard := range tsProjectBackendShards {
			command := shardCommand(toml, shard)
			Expect(command).NotTo(BeEmpty(), shard)
			Expect(command).To(ContainSubstring("go test -race -timeout 35m"), shard)
			Expect(command).To(ContainSubstring("-run Acceptance"), shard)
			Expect(flagValues(command, "ginkgo.label-filter")).To(Equal([]string{"ts-project-backend"}), shard)
			Expect(command).To(ContainSubstring("-ginkgo.fail-on-empty"), "a shard whose pattern matches nothing must fail, not pass: "+shard)
			Expect(taskBody(toml, shard)).To(ContainSubstring(`"js-install"`), "each shard copies the installed compiler, so it needs the install first: "+shard)
		}
	})

	It("selects each cmd/coach spec file in exactly one shard: two focused shards, and a remainder that skips what they focus", func() {
		layer := flagValues(shardCommand(toml, "ts-project-backend-shard-layer"), "ginkgo.focus-file")
		project := flagValues(shardCommand(toml, "ts-project-backend-shard-project"), "ginkgo.focus-file")
		restSkip := flagValues(shardCommand(toml, "ts-project-backend-shard-rest"), "ginkgo.skip-file")

		Expect(layer).NotTo(BeEmpty())
		Expect(project).NotTo(BeEmpty())
		Expect(restSkip).To(ConsistOf(append(append([]string{}, layer...), project...)),
			"the remainder is the complement of the focused shards only if it skips exactly their patterns")
		Expect(flagValues(shardCommand(toml, "ts-project-backend-shard-layer"), "ginkgo.skip-file")).To(BeEmpty())
		Expect(flagValues(shardCommand(toml, "ts-project-backend-shard-project"), "ginkgo.skip-file")).To(BeEmpty())
	})

	It("runs internal/codesignalcli in the remainder shard only, and cmd/coach in all three", func() {
		for _, shard := range tsProjectBackendShards {
			Expect(packageArguments(shardCommand(toml, shard))).To(ContainElement("./cmd/coach/..."), shard)
		}
		Expect(packageArguments(shardCommand(toml, "ts-project-backend-shard-rest"))).To(ContainElement("./internal/codesignalcli"))
		Expect(packageArguments(shardCommand(toml, "ts-project-backend-shard-layer"))).NotTo(ContainElement("./internal/codesignalcli"))
		Expect(packageArguments(shardCommand(toml, "ts-project-backend-shard-project"))).NotTo(ContainElement("./internal/codesignalcli"))
	})

	It("runs each shard on its own runner, in both Node legs, so the shards do not share the four cores that made in-job sharding no faster", func() {
		yml := readRepoText(".github/workflows/ci.yml")
		for _, job := range []string{"ts-project-backend", "ts-project-backend-node26"} {
			body := jobBody(yml, job)
			Expect(body).To(MatchRegexp(`(?m)^    strategy:`), job)
			Expect(body).To(ContainSubstring("fail-fast: false"), "one red shard must not cancel the others and hide their results: "+job)
			var listed []string
			for _, shard := range tsProjectBackendShards {
				listed = append(listed, strings.TrimPrefix(shard, "ts-project-backend-shard-"))
			}
			Expect(body).To(ContainSubstring("shard: ["+strings.Join(listed, ", ")+"]"),
				"the matrix must name every shard task, or a shard never runs in CI: "+job)
			Expect(body).To(ContainSubstring("mise run ts-project-backend-shard-${{ matrix.shard }}"), job)
		}
	})
})
