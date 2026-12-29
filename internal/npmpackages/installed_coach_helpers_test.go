package npmpackages_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const withoutExecve = "delete process.execve;"

func onPlatform(platform, architecture string) string {
	return `Object.defineProperty(process, "platform", { value: "` + platform + `" });` +
		`Object.defineProperty(process, "arch", { value: "` + architecture + `" });`
}

// installation is a node_modules folder that holds packed packages where a package manager puts them.
type installation struct {
	root string
}

func installedPackages(set packedSet) installation {
	GinkgoHelper()
	project := installation{root: GinkgoT().TempDir()}
	for name := range set.packages {
		project.install(set, name)
	}
	bin := filepath.Join(project.root, "node_modules", ".bin")
	Expect(os.MkdirAll(bin, 0o755)).To(Succeed())
	entry := set.packages[mainPackage].manifest["bin"].(map[string]any)["coach"].(string)
	Expect(os.Symlink(filepath.Join("..", mainPackage, entry), filepath.Join(bin, "coach"))).To(Succeed())
	return project
}

func (project installation) install(set packedSet, name string) {
	GinkgoHelper()
	project.remove(name)
	for path, file := range set.packages[name].files {
		target := project.path(name, path)
		Expect(os.MkdirAll(filepath.Dir(target), 0o755)).To(Succeed())
		Expect(os.WriteFile(target, file.body, os.FileMode(file.mode))).To(Succeed())
	}
}

func (project installation) remove(name string) {
	GinkgoHelper()
	Expect(os.RemoveAll(project.path(name))).To(Succeed())
}

func (project installation) path(name string, elements ...string) string {
	return filepath.Join(append([]string{project.root, "node_modules", name}, elements...)...)
}

// coach returns a command that runs the installed coach. Node runs preload, a line of JavaScript, before the launcher.
func (project installation) coach(preload string, arguments ...string) *exec.Cmd {
	GinkgoHelper()
	command := exec.Command(filepath.Join(project.root, "node_modules", ".bin", "coach"), arguments...)
	command.Env = os.Environ()
	if preload != "" {
		script := filepath.Join(GinkgoT().TempDir(), "preload.cjs")
		Expect(os.WriteFile(script, []byte(preload), 0o644)).To(Succeed())
		command.Env = append(command.Env, "NODE_OPTIONS=--require="+script)
	}
	return command
}

type coachReport struct {
	Platform  string   `json:"platform"`
	Args      []string `json:"args"`
	Directory string   `json:"directory"`
	Marker    string   `json:"marker"`
	Stdin     string   `json:"stdin"`
	PID       int      `json:"pid"`
}

func run(command *exec.Cmd) scriptResult {
	GinkgoHelper()
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	err := command.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		Expect(err).NotTo(HaveOccurred())
	}
	return scriptResult{exitCode: command.ProcessState.ExitCode(), stdout: stdout.String(), stderr: stderr.String()}
}

func reportFrom(result scriptResult) coachReport {
	GinkgoHelper()
	Expect(result.exitCode).To(BeZero(), result.stderr)
	var report coachReport
	Expect(json.Unmarshal([]byte(result.stdout), &report)).To(Succeed(), result.stdout)
	return report
}

func hostTarget() string {
	GinkgoHelper()
	result := runNode("-p", "`${process.platform}-${process.arch}`")
	Expect(result.exitCode).To(BeZero(), result.stderr)
	return strings.TrimSpace(result.stdout)
}
