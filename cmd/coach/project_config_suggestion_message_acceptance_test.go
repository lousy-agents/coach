package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const defaultWrittenMessage = "coach codesignal --suggest-project-config: wrote .lousy-agents/coach.json. " +
	"Scans that do not pass --project-config read this file from now on. " +
	`It turns on project analysis and report schema_version "2". ` +
	"The file is not committed. It lists Go roots only, no layers. " +
	"Review or edit it, then commit it. Delete it to return to file-local scans. " +
	"Next: coach codesignal --baseline"

var _ = Describe("coach codesignal --baseline --suggest-project-config (Go): the message says what was written and what reads it", func() {
	goRepo := func() string {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", "module example.com/message\n\ngo 1.25\n")
		commitFile(repo, "main.go", "package main\n\nfunc main() {}\n")
		return repo
	}

	seedDefaultPolicy := func(repo string) []byte {
		original := []byte("do-not-touch\n")
		Expect(os.MkdirAll(filepath.Join(repo, ".lousy-agents"), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(repo, ".lousy-agents", "coach.json"), original, 0o644)).To(Succeed())
		return original
	}

	primaryDiagnostic := func(stderr []byte) (code, message string) {
		var envelope suggestionEnvelopeDoc
		Expect(json.Unmarshal(stderr, &envelope)).To(Succeed(), "stderr: %s", stderr)
		Expect(envelope.Diagnostics).To(HaveLen(1), "stderr: %s", stderr)
		return envelope.Diagnostics[0].Code, envelope.Diagnostics[0].Message
	}

	When("no --output is passed and .lousy-agents/coach.json does not exist", func() {
		It("names the file it wrote, says later scans read it and it is uncommitted and roots-only, says how to revert, and names the next command", func() {
			repo := goRepo()

			_, stderr, exitCode := runCoachOnTerminal(repo, nil, "codesignal", "--baseline", "--suggest-project-config")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			code, message := primaryDiagnostic(stderr)
			Expect(code).To(Equal("project_config_suggestion_ready"))
			Expect(message).To(Equal(defaultWrittenMessage))
		})
	})

	When("--output names a path that does not exist", func() {
		It("names the file it wrote and says scans read it only through --project-config or after it is moved into place", func() {
			repo := goRepo()

			_, stderr, exitCode := runCoachOnTerminal(repo, nil, "codesignal", "--baseline", "--suggest-project-config", "--output", "candidate.json")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			code, message := primaryDiagnostic(stderr)
			Expect(code).To(Equal("project_config_suggestion_ready"))
			Expect(message).To(Equal(
				"coach codesignal --suggest-project-config: wrote candidate.json. " +
					"Scans do not read this file. " +
					"To use it, pass --project-config candidate.json, or move it to .lousy-agents/coach.json."))
		})
	})

	When("--output names .lousy-agents/coach.json, the path scans read", func() {
		It("says what the default write says, because later scans read the file", func() {
			repo := goRepo()
			Expect(os.MkdirAll(filepath.Join(repo, ".lousy-agents"), 0o755)).To(Succeed())

			_, stderr, exitCode := runCoachOnTerminal(repo, nil, "codesignal", "--baseline", "--suggest-project-config", "--output", ".lousy-agents/coach.json")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			_, message := primaryDiagnostic(stderr)
			Expect(message).To(Equal(defaultWrittenMessage))
		})
	})

	When("--output names .lousy-agents/coach.json in another letter case on a case-insensitive filesystem", func() {
		It("says what the default write says, because the file written is the one scans read", func() {
			repo := goRepo()
			Expect(os.MkdirAll(filepath.Join(repo, ".lousy-agents"), 0o755)).To(Succeed())
			if _, err := os.Stat(filepath.Join(repo, ".LOUSY-AGENTS")); err != nil {
				Skip("this filesystem is case-sensitive, so no other spelling names the policy file")
			}

			_, stderr, exitCode := runCoachOnTerminal(repo, nil, "codesignal", "--baseline", "--suggest-project-config", "--output", ".Lousy-Agents/Coach.json")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			_, message := primaryDiagnostic(stderr)
			Expect(message).To(Equal(defaultWrittenMessage))
		})
	})

	When("--output names the root project.json and .lousy-agents/coach.json does not exist", func() {
		It("says scans read it while .lousy-agents/coach.json is absent, warn that it is deprecated, and how to keep using it", func() {
			repo := goRepo()

			_, stderr, exitCode := runCoachOnTerminal(repo, nil, "codesignal", "--baseline", "--suggest-project-config", "--output", "project.json")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			_, message := primaryDiagnostic(stderr)
			Expect(message).To(Equal(
				"coach codesignal --suggest-project-config: wrote project.json. " +
					"Scans that do not pass --project-config read this file while .lousy-agents/coach.json is absent, " +
					`which turns on project analysis and report schema_version "2", and they warn that project.json is deprecated. ` +
					"To keep using it, move it to .lousy-agents/coach.json."))
		})
	})

	When("no --output is passed and .lousy-agents/coach.json is committed but deleted on disk", func() {
		It("says the file replaces the committed copy and names git restore to go back to it", func() {
			repo := goRepo()
			commitFile(repo, ".lousy-agents/coach.json", "{\"schema_version\":\"1\",\"roots\":[\".\"]}\n")
			Expect(os.Remove(filepath.Join(repo, ".lousy-agents", "coach.json"))).To(Succeed())

			_, stderr, exitCode := runCoachOnTerminal(repo, nil, "codesignal", "--baseline", "--suggest-project-config")

			Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
			_, message := primaryDiagnostic(stderr)
			Expect(message).To(Equal(
				"coach codesignal --suggest-project-config: wrote .lousy-agents/coach.json. " +
					"Scans that do not pass --project-config read this file from now on. " +
					`It turns on project analysis and report schema_version "2". ` +
					"It replaces the committed copy. It lists Go roots only, no layers. " +
					"Review or edit it, then commit it, or run git restore .lousy-agents/coach.json to go back to the committed copy. " +
					"Next: coach codesignal --baseline"))
		})
	})

	When("no --output is passed and .lousy-agents/coach.json already exists", func() {
		It("names .lousy-agents/coach.json, says it was not changed, and offers --output only as the way to write a candidate beside it", func() {
			repo := goRepo()
			original := seedDefaultPolicy(repo)

			_, stderr, exitCode := runCoachOnTerminal(repo, nil, "codesignal", "--baseline", "--suggest-project-config")

			Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
			code, message := primaryDiagnostic(stderr)
			Expect(code).To(Equal("project_config_suggestion_output_exists"))
			Expect(message).To(Equal(
				"coach codesignal --suggest-project-config: .lousy-agents/coach.json already exists and was not changed. " +
					"To write a candidate beside it for comparison, rerun with --output <path>."))
			Expect(message).NotTo(ContainSubstring("--output target"))
			Expect(string(stderr)).To(ContainSubstring("rerun with --output <path>."), "a person reading raw stderr sees the placeholder as written, not HTML-escaped")

			untouched, err := os.ReadFile(filepath.Join(repo, ".lousy-agents", "coach.json"))
			Expect(err).NotTo(HaveOccurred())
			Expect(untouched).To(Equal(original))
		})
	})

	When("--output names a path that already exists", func() {
		It("keeps the --output wording", func() {
			repo := goRepo()
			Expect(os.WriteFile(filepath.Join(repo, "candidate.json"), []byte("do-not-touch\n"), 0o644)).To(Succeed())

			_, stderr, exitCode := runCoachOnTerminal(repo, nil, "codesignal", "--baseline", "--suggest-project-config", "--output", "candidate.json")

			Expect(exitCode).To(Equal(2), "stderr: %s", stderr)
			code, message := primaryDiagnostic(stderr)
			Expect(code).To(Equal("project_config_suggestion_output_exists"))
			Expect(message).To(Equal("coach codesignal --suggest-project-config: --output target already exists"))
		})
	})

	When("coach codesignal --help is read", func() {
		It("describes the Go write as live, read by later scans, without calling it never auto-applied", func() {
			stdout, stderr, _ := runCoachBinary(commandPath, GinkgoT().TempDir(), nil, "codesignal", "--help")

			help := string(stdout) + string(stderr)
			Expect(help).NotTo(ContainSubstring("never auto-applied"))
			Expect(help).To(ContainSubstring("generate a project config from Go module/workspace discovery at HEAD (requires --baseline and a person at a terminal: " +
				"refused with exit 2, writing nothing, when stdin is not a terminal, under --no-interactive, or with CI set). " +
				"Go: writes a roots-only config to .lousy-agents/coach.json, which later scans read, and prints it on stdout; " +
				"refuses if the file exists; does not prompt. " +
				"With --project-language typescript: runs an interactive guided-authoring session and writes only after you type approve"))
		})
	})
})
