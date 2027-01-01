package main

import (
	"encoding/json"
	"io/fs"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/gomega"
)

type initReport struct {
	SchemaVersion string  `json:"schema_version"`
	Status        string  `json:"status"`
	Revision      string  `json:"revision"`
	Language      string  `json:"language"`
	PolicyPath    string  `json:"policy_path"`
	Written       *string `json:"written"`
	Policy        *struct {
		SchemaVersion    string                      `json:"schema_version"`
		Roots            []string                    `json:"roots"`
		Layers           []map[string]any            `json:"layers"`
		ForbiddenImports []struct{ From, To string } `json:"forbidden_imports"`
	} `json:"policy"`
	Rules []struct {
		ID     string `json:"id"`
		State  string `json:"state"`
		From   string `json:"from"`
		To     string `json:"to"`
		Reason string `json:"reason"`
	} `json:"rules"`
	NextAction struct {
		Kind           string  `json:"kind"`
		RequiresPerson bool    `json:"requires_person"`
		Command        *string `json:"command"`
	} `json:"next_action"`
}

const (
	initErrorPrefix = "coach codesignal --init: "
	initPolicyPath  = ".lousy-agents/coach.json"
	// initRules is what the shop repository supports: cmd -> httpapi -> usecases -> store.
	initRuleCount = 6
)

// newShopRepo is a layered Go service. Its external test in store imports httpapi, which would make a cycle if test
// files were read.
func newShopRepo() string {
	repo := newTempGitRepo()
	commitFile(repo, "go.mod", "module example.com/shop\n\ngo 1.25\n")
	commitFile(repo, "internal/store/store.go", "package store\n\nfunc Orders() {}\n")
	commitFile(repo, "internal/usecases/orders.go", "package usecases\n\nimport \"example.com/shop/internal/store\"\n\nfunc Orders() { store.Orders() }\n")
	commitFile(repo, "internal/httpapi/server.go", "package httpapi\n\nimport \"example.com/shop/internal/usecases\"\n\nfunc Serve() { usecases.Orders() }\n")
	commitFile(repo, "cmd/server/main.go", "package main\n\nimport \"example.com/shop/internal/httpapi\"\n\nfunc main() { httpapi.Serve() }\n")
	commitFile(repo, "internal/store/store_test.go", "package store_test\n\nimport _ \"example.com/shop/internal/httpapi\"\n")
	return repo
}

func newSinglePackageRepo() string {
	repo := newTempGitRepo()
	commitFile(repo, "go.mod", "module example.com/one\n\ngo 1.25\n")
	commitFile(repo, "one.go", "package one\n")
	return repo
}

func runCoachInit(dir string, args ...string) (stdout, stderr []byte, exitCode int) {
	return runCoachBinary(commandPath, dir, nil, append([]string{"codesignal", "--init"}, args...)...)
}

func runCoachInitJSON(dir string, args ...string) initReport {
	stdout, stderr, exitCode := runCoachInit(dir, append([]string{"--format", "json"}, args...)...)
	ExpectWithOffset(1, exitCode).To(Equal(0), "stderr: %s", stderr)
	var report initReport
	ExpectWithOffset(1, json.Unmarshal(stdout, &report)).To(Succeed(), "stdout: %s", stdout)
	return report
}

func gitStatusOf(repo string) string {
	command := exec.Command("git", "status", "--porcelain", "--untracked-files=all", "--ignored")
	command.Dir = repo
	output, err := command.Output()
	Expect(err).NotTo(HaveOccurred())
	return string(output)
}

func filesUnder(dir string) []string {
	var files []string
	Expect(filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && path != dir {
			files = append(files, path)
		}
		return err
	})).To(Succeed())
	return files
}

func lowerCaseImports(report initReport) []map[string]string {
	var imports []map[string]string
	for _, forbidden := range report.Policy.ForbiddenImports {
		imports = append(imports, map[string]string{"from": forbidden.From, "to": forbidden.To})
	}
	return imports
}

func initFullRevision(repo string) string {
	command := exec.Command("git", "rev-parse", "HEAD")
	command.Dir = repo
	output, err := command.Output()
	Expect(err).NotTo(HaveOccurred())
	return string(output)
}
