package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type initLanguagesReport struct {
	Status         string `json:"status"`
	Language       string `json:"language"`
	PolicyPath     string `json:"policy_path"`
	OtherLanguages []struct {
		Language string `json:"language"`
		Files    int    `json:"files"`
		Command  string `json:"command"`
	} `json:"other_languages"`
	Policy *struct {
		Language         string                      `json:"language"`
		Roots            []string                    `json:"roots"`
		ForbiddenImports []struct{ From, To string } `json:"forbidden_imports"`
	} `json:"policy"`
	FileRules []string `json:"file_rules"`
	Rules     []struct {
		ID               string `json:"id"`
		State            string `json:"state"`
		Reason           string `json:"reason"`
		TurnOn           string `json:"turn_on"`
		CompilerEnforced *bool  `json:"compiler_enforced"`
	} `json:"rules"`
	Written            *string  `json:"written"`
	UnfollowedPackages []string `json:"unfollowed_packages"`
	Unproposed         struct {
		Unrelated   initReportPairs `json:"unrelated"`
		NotFollowed initReportPairs `json:"not_followed"`
	} `json:"unproposed"`
	NextAction struct {
		Kind           string  `json:"kind"`
		RequiresPerson bool    `json:"requires_person"`
		Command        *string `json:"command"`
	} `json:"next_action"`
}

const initTSConfig = `{"compilerOptions":{"module":"esnext","moduleResolution":"bundler","noEmit":true},"include":["src"]}` + "\n"

// commitTypeScriptShop commits a layered TypeScript project whose routes and services import db, one of them by the
// .js spelling of a .ts file.
func commitTypeScriptShop(repo string) {
	commitFile(repo, ".gitignore", "node_modules/\n")
	commitFile(repo, "tsconfig.json", initTSConfig)
	commitFile(repo, "src/db/client.ts", "export const query = (sql: string) => sql\n")
	commitFile(repo, "src/routes/orders.ts", "import { query } from '../db/client.js'\n\nexport const orders = () => query('orders')\n")
	commitFile(repo, "src/services/billing.ts", "import { query } from '../db/client'\n\nexport const bill = () => query('bill')\n")
}

// newTypeScriptShopRepo is the TypeScript shop with the compiler its install would hold, which names the version coach fetches.
func newTypeScriptShopRepo() string {
	GinkgoHelper()
	skipWithoutRealTypeScriptCompiler()
	repo := newTempGitRepo()
	commitTypeScriptShop(repo)
	commitFile(repo, "package.json", tsRealCompilerPackageJSON(realTypescriptVersion()))
	installRealTypescriptCompiler(repo, true)
	return repo
}

func runCoachInitLanguages(dir string, env []string, args ...string) (initLanguagesReport, string) {
	GinkgoHelper()
	stdout, stderr, exitCode := runCoachBinary(commandPath, dir, env, append([]string{"codesignal", "--init", "--format", "json"}, args...)...)
	Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
	var report initLanguagesReport
	Expect(json.Unmarshal(stdout, &report)).To(Succeed(), "stdout: %s", stdout)
	return report, string(stderr)
}

// pathOfOnly is a PATH directory holding the host's git and the named stubs, and nothing else.
func pathOfOnly(stubs map[string]string) string {
	GinkgoHelper()
	dir := GinkgoT().TempDir()
	Expect(os.Symlink(onPath("git"), filepath.Join(dir, "git"))).To(Succeed())
	for name, script := range stubs {
		Expect(os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+script+"\n"), 0o755)).To(Succeed())
	}
	return dir
}

type initReportPairs struct {
	Count  int         `json:"count"`
	Sample [][2]string `json:"sample"`
}
