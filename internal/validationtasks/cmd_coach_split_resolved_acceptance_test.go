package validationtasks

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v4"
)

// resolvedTask is the part of `mise tasks info --json` that decides what a task runs: mise reads dotted keys,
// [tasks.X.env] sub-tables and file tasks that the text of mise.toml does not show in the task's own table.
type resolvedTask struct {
	Source      string         `json:"source"`
	Dir         string         `json:"dir"`
	Run         []string       `json:"run"`
	Env         []string       `json:"env"`
	Depends     []any          `json:"depends"`
	DependsPost []any          `json:"depends_post"`
	WaitFor     []any          `json:"wait_for"`
	Tools       map[string]any `json:"tools"`
}

func requireMise() {
	GinkgoHelper()
	if _, err := exec.LookPath("mise"); err != nil {
		if os.Getenv("COACH_REQUIRE_REAL_MISE") != "" {
			Fail(fmt.Sprintf("mise is required on PATH here: %v", err))
		}
		Skip(fmt.Sprintf("mise is not on PATH: %v", err))
	}
}

func miseJSON(target any, arguments ...string) {
	GinkgoHelper()
	command := exec.Command("mise", arguments...)
	command.Dir = filepath.Join("..", "..")
	output, err := command.Output()
	Expect(err).NotTo(HaveOccurred(), "mise %v", arguments)
	Expect(json.Unmarshal(output, target)).To(Succeed(), "mise %v: %s", arguments, output)
}

func workflowTopLevel(workflow string) map[string]any {
	GinkgoHelper()
	var document map[string]any
	Expect(yaml.Unmarshal([]byte(workflow), &document)).To(Succeed())
	return document
}

var miseRunStep = regexp.MustCompile(`^mise run [a-z0-9-]+$`)

var _ = Describe("each part of the test task as mise and Actions resolve it, not only as its text reads", func() {
	var toml, yml, root string

	BeforeEach(func() {
		toml = readRepoText("mise.toml")
		yml = readRepoText(".github/workflows/ci.yml")
		var err error
		root, err = filepath.Abs(filepath.Join("..", ".."))
		Expect(err).NotTo(HaveOccurred())
	})

	DescribeTable("resolves the part from mise.toml's own table, running only its command, with no env, dependency, tool or directory of its own",
		func(task string) {
			requireMise()
			var resolved resolvedTask
			miseJSON(&resolved, "tasks", "info", task, "--json")

			Expect(resolved.Source).To(Equal(filepath.Join(root, "mise.toml")), "a file task of the same name replaces the mise.toml task")
			Expect(resolved.Run).To(Equal(taskRunCommands(toml, task)), "mise runs something other than the command these specs read")
			Expect(resolved.Env).To(BeEmpty(), "an env, written as a dotted key or a sub-table, reaches go test unseen")
			Expect(resolved.Depends).To(BeEmpty(), "a dependency runs another part in this job")
			Expect(resolved.DependsPost).To(BeEmpty(), "a dependency runs another part in this job")
			Expect(resolved.WaitFor).To(BeEmpty())
			Expect(resolved.Tools).To(BeEmpty(), "a task-level tool can replace the pinned go")
			Expect(resolved.Dir).To(Equal(root), "another directory changes which packages ./... names")
		},
		Entry("test-rest-packages", "test-rest-packages"),
		Entry("test-rest-coach", "test-rest-coach"),
		Entry("test-policy", "test-policy"),
	)

	It("sets no GOFLAGS in mise's environment, which every task's go test would read", func() {
		requireMise()
		var env map[string]string
		miseJSON(&env, "env", "--json")
		Expect(env).NotTo(HaveKey("GOFLAGS"))
	})

	It("gives the workflow no top-level env or defaults, which reach every step of every job", func() {
		Expect(workflowTopLevel(yml)).NotTo(HaveKey("env"))
		Expect(workflowTopLevel(yml)).NotTo(HaveKey("defaults"))
	})

	It("runs nothing in verify but mise tasks, so no step before the test step can write GITHUB_ENV or change the shell", func() {
		for _, run := range jobRunCommands(yml, "verify") {
			Expect(run).To(MatchRegexp(miseRunStep.String()), "verify step %q", run)
		}
	})
})
