package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var commandPath string

func TestNoshowScanAcceptance(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "noshow-scan command acceptance suite")
}

var _ = BeforeSuite(func() {
	directory, err := os.MkdirTemp("", "noshow-scan-acceptance-*")
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(os.RemoveAll, directory)
	commandPath = filepath.Join(directory, "noshow-scan")
	output, err := exec.Command("go", "build", "-o", commandPath, ".").CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "building the command: %s", output)
})

// processLimit ends a command that hangs, as one that opened a named pipe would.
const processLimit = 30 * time.Second

type outcome struct {
	stdout, stderr []byte
	exitCode       int
}

type invocation struct {
	stdin     []byte
	arguments []string
	env       []string
	dir       string
}

func invoke(in invocation) outcome {
	GinkgoHelper()
	ctx, cancel := context.WithTimeout(context.Background(), processLimit)
	defer cancel()
	command := exec.CommandContext(ctx, commandPath, in.arguments...)
	command.Stdin = bytes.NewReader(in.stdin)
	command.Env = in.env
	command.Dir = in.dir
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	err := command.Run()
	Expect(ctx.Err()).NotTo(HaveOccurred(), "the command did not end in %s", processLimit)
	if err != nil {
		var exit *exec.ExitError
		Expect(errors.As(err, &exit)).To(BeTrue(), "running the command: %v", err)
		return outcome{stdout.Bytes(), stderr.Bytes(), exit.ExitCode()}
	}
	return outcome{stdout.Bytes(), stderr.Bytes(), 0}
}

// requestFor is a request that the command accepts for root; each spec changes only what it is about.
func requestFor(root string) map[string]any {
	return map[string]any{
		"schema_version": "1",
		"root":           root,
		"ignored":        []string{},
		"deadline":       time.Now().Add(processLimit).Format(time.RFC3339Nano),
	}
}

func encoded(request map[string]any) []byte {
	GinkgoHelper()
	body, err := json.Marshal(request)
	Expect(err).NotTo(HaveOccurred())
	return body
}

type answer struct {
	SchemaVersion string          `json:"schema_version"`
	Report        json.RawMessage `json:"report"`
}

// scanned runs an accepted request and returns the answer it printed.
func scanned(request map[string]any) answer {
	GinkgoHelper()
	result := invoke(invocation{stdin: encoded(request)})
	Expect(result.exitCode).To(Equal(0), "stderr: %s", result.stderr)
	Expect(result.stderr).To(BeEmpty())
	var got answer
	decoder := json.NewDecoder(bytes.NewReader(result.stdout))
	decoder.DisallowUnknownFields()
	Expect(decoder.Decode(&got)).To(Succeed(), "stdout: %s", result.stdout)
	return got
}

func write(root, name, content string) {
	GinkgoHelper()
	path := filepath.Join(root, filepath.FromSlash(name))
	Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
	Expect(os.WriteFile(path, []byte(content), 0o644)).To(Succeed())
}

func link(root, name, target string) {
	GinkgoHelper()
	path := filepath.Join(root, filepath.FromSlash(name))
	Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
	Expect(os.Symlink(target, path)).To(Succeed())
}
