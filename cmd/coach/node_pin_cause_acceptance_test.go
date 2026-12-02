package main

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// Coach starts node outside the repository, so the node that a repository pins for itself, in the files that version managers
// read, is not the node it checks. When the node it does check is not supported, the report says that the repository pins one, and
// where, so that a repository whose own node is a supported one is not left with a failure that names no cause.
var _ = Describe("a node that the repository pins is named when the node that is checked is not supported", func() {
	pins := []struct{ file, contents string }{
		{"mise.toml", "[tools]\nnode = \"24\"\n"},
		{".tool-versions", "nodejs 24.1.0\n"},
		{".nvmrc", "24\n"},
		{".node-version", "24.1.0\n"},
	}

	check := func(files map[string]string, nodeVersion string) (runtimeDetail, text string) {
		GinkgoHelper()
		repo := newTempGitRepo()
		commitFile(repo, "package.json", `{"name":"example","version":"1.0.0","devDependencies":{"typescript":"7.0.2"}}`+"\n")
		writeInstalledTypescript(repo, "7.0.2")
		commitFile(repo, "project.json", `{"schema_version":"1","roots":["."]}`+"\n")
		for name, contents := range files {
			commitFile(repo, name, contents)
		}
		path := pathWithStubNode(nodeVersion)
		args := []string{"--baseline", "--check-project", "--project-language", "typescript", "--project-config", "project.json"}

		stdout, stderr, exitCode := runCoachCheckProjectEnv(repo, path, append(args, "--format", "json")...)
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		var doc readinessResultDoc
		Expect(json.Unmarshal(stdout, &doc)).To(Succeed(), "stdout: %s", stdout)
		textStdout, _, _ := runCoachCheckProjectEnv(repo, path, args...)
		return doc.Checks.Runtime.Detail, string(textStdout)
	}

	for _, pin := range pins {
		pin := pin
		It("names "+pin.file+" when it pins node and the node on PATH is not supported", func() {
			detail, text := check(map[string]string{pin.file: pin.contents}, "v22.10.0")

			Expect(detail).To(ContainSubstring(pin.file+" pins node"), "the cause is named: %q", detail)
			Expect(detail).To(ContainSubstring("does not read"), "and what Coach does about it: %q", detail)
			Expect(text).To(ContainSubstring(pin.file+" pins node"), "the text report carries it too")
		})
	}

	It("says nothing of a pin when the repository pins no node", func() {
		detail, _ := check(map[string]string{"mise.toml": "[tools]\ngo = \"1.25\"\n"}, "v22.10.0")

		Expect(detail).To(BeEmpty())
	})

	It("says nothing of a pin when the node that is checked is supported", func() {
		detail, _ := check(map[string]string{"mise.toml": "[tools]\nnode = \"24\"\n"}, "v24.9.9")

		Expect(detail).To(BeEmpty())
	})
})
