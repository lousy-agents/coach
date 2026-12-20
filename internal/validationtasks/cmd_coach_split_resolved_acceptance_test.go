package validationtasks

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v4"
)

// resolvedTaskShape lists the fields of `mise tasks info --json` a part may set: mise also reads dotted keys,
// [tasks.X.env] sub-tables, quoted keys and file tasks that the text of mise.toml does not show in the task's own
// table, and any other field (shell, sources, outputs, env, depends, tools, ...) can change or skip what runs.
var resolvedTaskShape = []string{"name", "description", "source", "config_sources", "dir", "run", "usage_spec"}

// zeroJSON reports whether a decoded JSON value is null, false, zero, empty, or an object of such values.
func zeroJSON(value any) bool {
	switch typed := value.(type) {
	case nil:
		return true
	case bool:
		return !typed
	case float64:
		return typed == 0
	case string:
		return typed == ""
	case []any:
		return len(typed) == 0
	case map[string]any:
		for _, field := range typed {
			if !zeroJSON(field) {
				return false
			}
		}
		return true
	}
	return false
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
			var resolved map[string]any
			miseJSON(&resolved, "tasks", "info", task, "--json")

			Expect(resolved["source"]).To(Equal(filepath.Join(root, "mise.toml")), "a file task of the same name replaces the mise.toml task")
			Expect(resolved["run"]).To(Equal(anySlice(taskRunCommands(toml, task))), "mise runs something other than the command these specs read")
			Expect(resolved["dir"]).To(Equal(root), "another directory changes which packages ./... names")
			for field, value := range resolved {
				if !slices.Contains(resolvedTaskShape, field) {
					Expect(zeroJSON(value)).To(BeTrue(), "%s sets %s = %v, which can change or skip what it runs", task, field, value)
				}
			}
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

	It("sets up verify, and so the other parts, with exactly checkout, mise and the Go cache, and mise from its pinned inputs alone, so no setup step can export an env to the test step", func() {
		var uses []string
		for _, step := range jobSteps(workflowJob(yml, "verify")) {
			if action, ok := step["uses"].(string); ok {
				uses = append(uses, strings.SplitN(action, "@", 2)[0])
				if strings.HasPrefix(action, "jdx/mise-action@") {
					with, _ := step["with"].(map[string]any)
					Expect(mapKeys(with)).To(ConsistOf("version", "install_args", "experimental"), "mise_toml and other inputs add config the repository's mise.toml does not show")
				}
			}
		}
		Expect(uses).To(Equal([]string{"actions/checkout", "jdx/mise-action", "actions/cache"}))
	})

	It("runs nothing in verify but mise tasks, so no step before the test step can write GITHUB_ENV or change the shell", func() {
		for _, run := range jobRunCommands(yml, "verify") {
			Expect(run).To(MatchRegexp(miseRunStep.String()), "verify step %q", run)
		}
	})
})

func anySlice(values []string) []any {
	converted := make([]any, len(values))
	for i, value := range values {
		converted[i] = value
	}
	return converted
}
