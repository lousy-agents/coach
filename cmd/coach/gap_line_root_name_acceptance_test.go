package main

import (
	"encoding/json"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// rootJSON is root as a JSON string, with every control character escaped the way project.json writes it.
func rootJSON(root string) string {
	encoded, err := json.Marshal(root)
	Expect(err).NotTo(HaveOccurred())
	return string(encoded)
}

// A root name is read from project.json, and a directory can carry an escape or a NEL in its name. The gap line names the
// root it found the compiler at, so that name is escaped on both scans, like the installed version.
var _ = Describe("The scan's compiler gap line escapes a root name it names, on both scans", Label("ts-project-backend"), func() {
	scanWithRoot := func(root string, terminal bool) []byte {
		repo := newTempGitRepo()
		commitFile(repo, "project.json", `{"schema_version":"1","roots":[`+rootJSON(root)+`]}`+"\n")
		commitFile(repo, root+"/package.json", `{"name":"app","private":true,"devDependencies":{"typescript":"^5.4.0"}}`+"\n")
		commitFile(repo, root+"/tsconfig.json", `{"compilerOptions":{}}`+"\n")
		commitFile(repo, root+"/src/a.ts", "export const A = 1;\n")
		writeWorktreeFile(repo, root+"/node_modules/typescript/package.json", `{"name":"typescript","version":"5.9.3"}`+"\n")
		if terminal {
			_, stderr, _, _ := runCoachBinaryWithControllingTerminal(commandPath, repo, stubToolchainEnv(pathWithStubNode("v24.9.9")), "",
				"codesignal", "--baseline", "--project-config", "project.json", "--project-language", "typescript")
			return stderr
		}
		_, stderr, _ := runCoachCodesignalBaselineRaw(repo, "--project-config", "project.json", "--project-language", "typescript")
		return stderr
	}

	expectNoRawRootCharacters := func(stderr []byte) {
		for _, raw := range []string{"\x1b", "\a", "\r", "\u0085"} {
			Expect(string(stderr)).NotTo(ContainSubstring(raw), "no raw %q reaches stderr: %q", raw, stderr)
		}
	}

	It("a root name with an escape and a BEL is quoted on the gap line, non-terminal scan", func() {
		stderr := scanWithRoot("pkg\x1b]0;PWN\x07", false)
		expectNoRawRootCharacters(stderr)
		Expect(string(stderr)).To(ContainSubstring(`"pkg\x1b]0;PWN\a"@5.9.3`), "stderr: %q", stderr)
	})

	It("a root name with an escape and a BEL is quoted on the gap line, terminal scan", func() {
		stderr := scanWithRoot("pkg\x1b]0;PWN\x07", true)
		expectNoRawRootCharacters(stderr)
		Expect(string(stderr)).To(ContainSubstring(`"pkg\x1b]0;PWN\a"@5.9.3`), "stderr: %q", stderr)
	})

	It("a root name with a NEL is quoted on the gap line, non-terminal scan", func() {
		stderr := scanWithRoot("pkg\u0085x", false)
		expectNoRawRootCharacters(stderr)
		Expect(string(stderr)).To(ContainSubstring(`"pkg\u0085x"@5.9.3`), "stderr: %q", stderr)
	})

	It("a plain root name is printed as it is", func() {
		stderr := scanWithRoot("packages-web", false)
		Expect(strings.Contains(string(stderr), `"packages-web"`)).To(BeFalse(), "a printable root is not quoted: %q", stderr)
		Expect(string(stderr)).To(ContainSubstring("packages-web@5.9.3"), "stderr: %q", stderr)
	})
})
