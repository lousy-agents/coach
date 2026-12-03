package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// coldScanDeadline is the analysis deadline a Go project scan runs under: on an empty build cache it also pays for
// compiling the packages the scan loads (#1023), so this is the margin the spec keeps. A row below holds it equal to the
// production goProjectBuildWallTime, which cmd/coach cannot import.
const coldScanDeadline = 60 * time.Second

// coldCacheFloorBytes is the least a scan on the spec's empty build cache writes there; a scan that runs on any other
// cache writes nothing to it. The scan of the small repository writes about 89 MB.
const coldCacheFloorBytes = 10 << 20

var goProjectBuildWallTimeDecl = regexp.MustCompile(`(?m)^const goProjectBuildWallTime = (\d+) \* time\.Second$`)

const coldCacheHandlers = `package handlers

import (
	"net/http"

	"example.com/app/pkg/service"
)

func Handler(w http.ResponseWriter, r *http.Request) { service.LoadUser() }
`

// emptyGoCache is a build cache of the spec's own, set on the child process only and removed afterwards, so the scan
// starts cold without touching the cache of the machine that runs the suite.
func emptyGoCache() string {
	GinkgoHelper()
	dir, err := os.MkdirTemp("", "coach-cold-gocache-")
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() {
		_ = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
			if err == nil && entry.IsDir() {
				_ = os.Chmod(path, 0o755)
			}
			return nil
		})
		Expect(os.RemoveAll(dir)).To(Succeed())
	})
	return dir
}

func goCacheBytes(dir string) int64 {
	var total int64
	_ = filepath.WalkDir(dir, func(_ string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			if info, infoErr := entry.Info(); infoErr == nil {
				total += info.Size()
			}
		}
		return nil
	})
	return total
}

var _ = Describe("a first strict scan of a small Go repository on a cold build cache completes (Refs #282)", func() {
	It("exits 0 with complete project coverage under --fail-on-incomplete-coverage, within the analysis deadline", func() {
		repo := newTempGitRepo()
		commitFile(repo, "go.mod", goModuleFile)
		commitFile(repo, "pkg/service/service.go", servicePackageFile)
		commitFile(repo, "pkg/handlers/handlers.go", coldCacheHandlers)
		commitFile(repo, "project.json", goLayerBypassPolicyConfigJSON)
		cache := emptyGoCache()

		start := time.Now()
		stdout, stderr, exitCode := runCoachBinary(commandPath, repo, append(os.Environ(), "GOCACHE="+cache),
			"codesignal", "--baseline", "--project-config", "project.json", "--fail-on-incomplete-coverage", "--format=json")
		elapsed := time.Since(start)
		GinkgoWriter.Printf("cold scan: %s, cold GOCACHE %d bytes\n", elapsed.Round(time.Second), goCacheBytes(cache))

		var report struct {
			ProjectCoverage struct {
				Complete    bool `json:"complete"`
				Diagnostics []struct {
					Code string `json:"code"`
				} `json:"diagnostics"`
			} `json:"project_coverage"`
		}
		Expect(json.Unmarshal(stdout, &report)).To(Succeed(), "stderr: %s", stderr)
		var codes []string
		for _, diagnostic := range report.ProjectCoverage.Diagnostics {
			codes = append(codes, diagnostic.Code)
		}
		Expect(strings.Join(codes, " ")).NotTo(ContainSubstring("budget_exceeded"),
			"cold load exceeded budget: the first scan on an empty GOCACHE took %s against the %s analysis deadline (goProjectBuildWallTime). "+
				"This spec always runs on a fresh empty GOCACHE, so a rerun is cold again. Rerun on a less loaded runner; if it fails there too, the cold path has regressed (see #1023)",
			elapsed.Round(time.Second), coldScanDeadline)
		Expect(exitCode).To(Equal(0), "stderr: %s", stderr)
		Expect(report.ProjectCoverage.Complete).To(BeTrue(), "%s", stdout)
		Expect(goCacheBytes(cache)).To(BeNumerically(">", coldCacheFloorBytes),
			"the scan must have compiled into the spec's own empty GOCACHE, or it did not start cold")
	})

	It("keeps its deadline equal to the production goProjectBuildWallTime", func() {
		declarations := goProjectBuildWallTimeDecl.FindAllStringSubmatch(repositoryText("internal/codesignalcli/go_project_backend.go"), -1)
		Expect(declarations).To(HaveLen(1), "goProjectBuildWallTime is not declared exactly once where the spec expects it")
		seconds, err := strconv.Atoi(declarations[0][1])
		Expect(err).NotTo(HaveOccurred())

		Expect(time.Duration(seconds)*time.Second).To(Equal(coldScanDeadline),
			"coldScanDeadline has drifted from production goProjectBuildWallTime")
	})
})
