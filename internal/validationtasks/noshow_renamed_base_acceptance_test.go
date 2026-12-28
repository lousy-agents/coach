package validationtasks

import (
	"os"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// commitUnderOldName commits files below pkg/doctor, the package's name before it became pkg/noshow, and returns the
// new commit's SHA.
func (r specHistoryRepos) commitUnderOldName(files map[string]string) string {
	GinkgoHelper()
	for name, content := range files {
		path := filepath.Join(r.clone, "pkg", "doctor", filepath.FromSlash(name))
		Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
		Expect(os.WriteFile(path, []byte(content), 0o644)).To(Succeed())
	}
	r.git(r.clone, "add", "-A")
	r.git(r.clone, "commit", "-q", "-m", "under the old name")
	r.git(r.clone, "push", "-q", "origin", "HEAD:main")
	return trimmed(r.git(r.clone, "rev-parse", "HEAD"))
}

// latencyBaseFiles runs the script for the speed comparison on base and returns the folder it wrote.
func (r specHistoryRepos) latencyBaseFiles(base string) string {
	GinkgoHelper()
	out := filepath.Join(GinkgoT().TempDir(), "base")
	command := exec.Command(repositoryPath(noshowLatencyBaseScript), r.clone, out)
	command.Env = isolatedGitEnv(r.home, "COACH_NOSHOW_LATENCY_BASE="+base)
	output, err := command.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), string(output))
	return out
}

var _ = Describe("a base commit that still holds noshow as pkg/doctor", func() {
	var repos specHistoryRepos

	BeforeEach(func() {
		repos = newSpecHistoryRepos()
	})

	It("gives its spec record, so that the rename cannot drop an entry unseen", func() {
		base := repos.commitUnderOldName(map[string]string{"spec-digests.json": firstNoshowSpecRecord})

		run := repos.fetchBaseRecord("COACH_NOSHOW_SPEC_BASE_SHA=" + base)

		Expect(run.exitCode).To(Equal(0), run.output)
		Expect(run.record).To(Equal(firstNoshowSpecRecord))
	})

	It("is written for the speed comparison under the new name, with the same code", func() {
		base := repos.commitUnderOldName(map[string]string{
			"doctor.go":      "package doctor\n\nfunc loadedByDoctor() string { return \"doctor\" }\n",
			"osfs/osfs.go":   "package osfs\n\nimport _ \"example.com/m/pkg/doctor\"\n",
			"spec/rule.json": "{\"id\": \"doctor/broken-reference\"}\n",
		})

		out := repos.latencyBaseFiles(base)

		Expect(filepath.Join(out, "pkg", "doctor")).NotTo(BeADirectory())
		for name, want := range map[string]string{
			"doctor.go":      "package noshow\n\nfunc loadedByNoshow() string { return \"noshow\" }\n",
			"osfs/osfs.go":   "package osfs\n\nimport _ \"example.com/m/pkg/noshow\"\n",
			"spec/rule.json": "{\"id\": \"noshow/broken-reference\"}\n",
		} {
			content, err := os.ReadFile(filepath.Join(out, "pkg", "noshow", filepath.FromSlash(name)))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(Equal(want))
		}
		Expect(filepath.Glob(filepath.Join(out, "pkg", "noshow", "*", "*.bak"))).To(BeEmpty())
	})

	It("is left as it is where pkg/noshow is there too", func() {
		repos.commitRecord(secondNoshowSpecRecord)
		both := repos.commitUnderOldName(map[string]string{"spec-digests.json": firstNoshowSpecRecord})

		out := repos.latencyBaseFiles(both)
		run := repos.fetchBaseRecord("COACH_NOSHOW_SPEC_BASE_SHA=" + both)

		Expect(filepath.Glob(filepath.Join(out, "pkg", "*", "*"))).To(ConsistOf(
			filepath.Join(out, "pkg", "doctor", "spec-digests.json"), filepath.Join(out, "pkg", "noshow", "spec-digests.json")))
		Expect(run.record).To(Equal(secondNoshowSpecRecord))
	})
})
