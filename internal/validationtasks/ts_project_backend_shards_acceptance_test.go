package validationtasks

import (
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var tsProjectBackendShards = []string{
	"ts-project-backend-shard-layer-a",
	"ts-project-backend-shard-layer-b",
	"ts-project-backend-shard-project",
	tsProjectBackendRestShard,
}

// tsProjectBackendRestShard is the remainder: it skips what every other shard focuses on.
const tsProjectBackendRestShard = "ts-project-backend-shard-rest"

func focusedTSProjectBackendShards() []string {
	return slices.DeleteFunc(slices.Clone(tsProjectBackendShards), func(shard string) bool { return shard == tsProjectBackendRestShard })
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
			cli, passthrough, isGinkgo := ginkgoCommand(command)
			Expect(isGinkgo).To(BeTrue(), "a shard runs through the ginkgo CLI that go.mod pins: "+shard)
			Expect(cli).To(ContainElement("--race"), shard)
			Expect(passthrough).To(Equal([]string{"-test.run=Acceptance"}),
				"the CLI has no -run of its own, and without this the binary also runs every plain Test function: "+shard)
			Expect(ginkgoFlagValues(command, "label-filter")).To(Equal([]string{"ts-project-backend"}), shard)
			Expect(cli).To(ContainElement("--fail-on-empty"), "a shard whose pattern matches nothing must fail, not pass: "+shard)
			Expect(taskBody(toml, shard)).To(ContainSubstring(`"js-install"`), "each shard copies the installed compiler, so it needs the install first: "+shard)
		}
	})

	It("passes the ginkgo CLI nothing but the flags these specs check and package paths, so a --dry-run, a second filter or an --x=false cannot slip in beside them", func() {
		allowed := []string{"--race", "-p", "--keep-going", "--fail-on-empty"}
		allowedPrefixes := []string{"--timeout=", "--label-filter=", "--focus-file=", "--skip-file=", "./"}
		for _, shard := range tsProjectBackendShards {
			command := shardCommand(toml, shard)
			Expect(strings.HasPrefix(command, "go tool ginkgo ")).To(BeTrue(), "nothing may run before the CLI, such as an environment assignment: "+shard)
			cli, _, _ := ginkgoCommand(command)
			for _, arg := range cli {
				known := slices.Contains(allowed, arg) || slices.ContainsFunc(allowedPrefixes, func(prefix string) bool { return strings.HasPrefix(arg, prefix) })
				Expect(known).To(BeTrue(), "an argument these specs do not check: %q in %s", arg, shard)
			}
		}
	})

	It("runs every shard's specs on as many processes as the runner has cores, so the serial, process-bound specs stop leaving three of four cores idle", func() {
		for _, shard := range tsProjectBackendShards {
			cli, _, _ := ginkgoCommand(shardCommand(toml, shard))
			Expect(cli).To(ContainElement("-p"), "-p sizes the process count from GOMAXPROCS, which follows the runner's CPUs and cgroup limit: "+shard)
			for _, arg := range cli {
				name, _, _ := strings.Cut(strings.TrimLeft(arg, "-"), "=")
				Expect(name).NotTo(BeElementOf("procs", "nodes"), "a fixed process count stops following the runner's cores: "+shard)
			}
		}
	})

	It("keeps running a shard's later suites after one fails, so a failure in cmd/coach does not hide internal/codesignalcli's result", func() {
		for _, shard := range tsProjectBackendShards {
			cli, _, _ := ginkgoCommand(shardCommand(toml, shard))
			Expect(cli).To(ContainElement("--keep-going"), shard)
		}
	})

	It("bounds each shard with the CLI's own 35 minute suite timeout, because the CLI starts each test binary with --test.timeout=0", func() {
		for _, shard := range tsProjectBackendShards {
			minutes, named := ginkgoTimeoutMinutes(shardCommand(toml, shard))
			Expect(named).To(BeTrue(), shard)
			Expect(minutes).To(Equal(35), shard)
		}
	})

	It("leaves both ts-project-backend jobs five minutes more than the shard timeout, so ginkgo reports where each process was before Actions cancels the job", func() {
		yml := readRepoText(".github/workflows/ci.yml")
		for _, job := range []string{"ts-project-backend", "ts-project-backend-node26"} {
			limit, named := jobTimeoutMinutes(yml, job)
			Expect(named).To(BeTrue(), job)
			for _, shard := range tsProjectBackendShards {
				timeout, named := ginkgoTimeoutMinutes(shardCommand(toml, shard))
				Expect(named).To(BeTrue(), shard)
				Expect(limit).To(BeNumerically(">=", timeout+5), job+" running "+shard)
			}
		}
	})

	It("selects each cmd/coach spec file in exactly one shard: focused shards, and a remainder that skips what they focus", func() {
		var focused []string
		for _, shard := range focusedTSProjectBackendShards() {
			patterns := ginkgoFlagValues(shardCommand(toml, shard), "focus-file")
			Expect(patterns).NotTo(BeEmpty(), shard)
			Expect(ginkgoFlagValues(shardCommand(toml, shard), "skip-file")).To(BeEmpty(), shard)
			focused = append(focused, patterns...)
		}
		rest := shardCommand(toml, tsProjectBackendRestShard)
		Expect(ginkgoFlagValues(rest, "skip-file")).To(ConsistOf(focused),
			"the remainder is the complement of the focused shards only if it skips exactly their patterns")
		Expect(ginkgoFlagValues(rest, "focus-file")).To(BeEmpty(),
			"a focus on the remainder would drop every file the focused shards do not name")
	})

	It("runs internal/codesignalcli in the remainder shard only, and cmd/coach in every shard", func() {
		for _, shard := range tsProjectBackendShards {
			Expect(packageArguments(shardCommand(toml, shard))).To(ContainElement("./cmd/coach/..."), shard)
		}
		Expect(packageArguments(shardCommand(toml, "ts-project-backend-shard-rest"))).To(ContainElement("./internal/codesignalcli"))
		for _, shard := range focusedTSProjectBackendShards() {
			Expect(packageArguments(shardCommand(toml, shard))).NotTo(ContainElement("./internal/codesignalcli"), shard)
		}
	})

	It("runs each shard on its own runner, in both Node legs, so each shard has a runner's cores to itself", func() {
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
