package validationtasks

import (
	"os"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const noshowLatencyBaseScript = ".github/scripts/fetch-noshow-latency-base.sh"

// fetchLatencyBase runs the script on a clone. It returns what the script wrote as pkg/noshow/spec-digests.json, a file
// that commitRecord gives other content in each commit.
func (r specHistoryRepos) fetchLatencyBase(clone string, env ...string) (record, output string, err error) {
	GinkgoHelper()
	out := filepath.Join(GinkgoT().TempDir(), "base")
	command := exec.Command(repositoryPath(noshowLatencyBaseScript), clone, out)
	command.Env = isolatedGitEnv(r.home, env...)
	said, err := command.CombinedOutput()
	written, _ := os.ReadFile(filepath.Join(out, filepath.FromSlash(noshowSpecRecordPath)))
	return string(written), string(said), err
}

// shallowClone is a checkout as GitHub Actions makes it: the one commit that is checked, and none before it.
func (r specHistoryRepos) shallowClone(branch string) string {
	GinkgoHelper()
	clone := filepath.Join(GinkgoT().TempDir(), "shallow")
	r.git(r.home, "clone", "-q", "--depth=1", "-b", branch, "file://"+r.origin, clone)
	return clone
}

var _ = Describe("finding the commit that noshow's speed is compared with (#1376)", func() {
	var repos specHistoryRepos

	BeforeEach(func() {
		repos = newSpecHistoryRepos()
	})

	When("CI checks a pull request's merge commit", func() {
		It("takes main as the pull request would merge into it, not the commit that the pull request started from", func() {
			repos.commitRecord(firstNoshowSpecRecord)
			repos.git(repos.clone, "branch", "change")
			repos.commitRecord(secondNoshowSpecRecord)
			repos.git(repos.clone, "checkout", "-q", "-b", "merged")
			repos.git(repos.clone, "checkout", "-q", "change")
			repos.git(repos.clone, "commit", "-q", "--allow-empty", "-m", "the change")
			repos.git(repos.clone, "checkout", "-q", "merged")
			repos.git(repos.clone, "merge", "-q", "--no-ff", "--no-edit", "change")
			repos.git(repos.clone, "push", "-q", "origin", "merged")

			record, output, err := repos.fetchLatencyBase(repos.shallowClone("merged"), "GITHUB_ACTIONS=true")

			Expect(err).NotTo(HaveOccurred(), output)
			Expect(record).To(Equal(secondNoshowSpecRecord))
		})
	})

	When("CI checks a commit in the merge queue or on main", func() {
		It("takes the commit before it", func() {
			repos.commitRecord(firstNoshowSpecRecord)
			repos.commitRecord(secondNoshowSpecRecord)

			record, output, err := repos.fetchLatencyBase(repos.shallowClone("main"), "GITHUB_ACTIONS=true")

			Expect(err).NotTo(HaveOccurred(), output)
			Expect(record).To(Equal(firstNoshowSpecRecord))
		})
	})

	When("a developer runs it", func() {
		It("takes the commit where the branch left main, however many commits the branch has", func() {
			repos.commitRecord(firstNoshowSpecRecord)
			repos.git(repos.clone, "checkout", "-q", "-b", "change")
			for range 2 {
				repos.git(repos.clone, "commit", "-q", "--allow-empty", "-m", "the change")
			}
			repos.git(repos.clone, "checkout", "-q", "main")
			repos.commitRecord(secondNoshowSpecRecord)
			repos.git(repos.clone, "checkout", "-q", "change")

			record, output, err := repos.fetchLatencyBase(repos.clone)

			Expect(err).NotTo(HaveOccurred(), output)
			Expect(record).To(Equal(firstNoshowSpecRecord))
		})

		It("takes the commit that they name, and leaves the clone as it was", func() {
			first := repos.commitRecord(firstNoshowSpecRecord)
			repos.commitRecord(secondNoshowSpecRecord)
			before := repos.git(repos.clone, "for-each-ref")

			record, output, err := repos.fetchLatencyBase(repos.clone, "COACH_NOSHOW_LATENCY_BASE="+first)

			Expect(err).NotTo(HaveOccurred(), output)
			Expect(record).To(Equal(firstNoshowSpecRecord))
			Expect(repos.git(repos.clone, "for-each-ref")).To(Equal(before))
			Expect(repos.git(repos.clone, "status", "--porcelain")).To(BeEmpty())
			Expect(filepath.Join(repos.clone, ".git", "FETCH_HEAD")).NotTo(BeAnExistingFile())
		})
	})

	When("git runs it, as a hook of the developer's clone", func() {
		It("still fetches a commit into a repository of its own", func() {
			first := repos.commitRecord(firstNoshowSpecRecord)
			repos.commitRecord(secondNoshowSpecRecord)
			shallow := repos.shallowClone("main")

			record, output, err := repos.fetchLatencyBase(shallow, "COACH_NOSHOW_LATENCY_BASE="+first, "GIT_DIR="+filepath.Join(shallow, ".git"))

			Expect(err).NotTo(HaveOccurred(), output)
			Expect(record).To(Equal(firstNoshowSpecRecord))
			Expect(repos.git(shallow, "rev-list", "--all", "--count")).To(Equal("1\n"))
			Expect(filepath.Join(shallow, ".git", "FETCH_HEAD")).NotTo(BeAnExistingFile())
		})
	})

	It("says what to do in a clone that does not reach back to where the branch left main", func() {
		repos.commitRecord(firstNoshowSpecRecord)
		repos.git(repos.clone, "checkout", "-q", "-b", "change")
		repos.git(repos.clone, "commit", "-q", "--allow-empty", "-m", "the change")
		repos.git(repos.clone, "push", "-q", "origin", "change")

		_, output, err := repos.fetchLatencyBase(repos.shallowClone("change"))

		Expect(err).To(HaveOccurred())
		Expect(output).To(ContainSubstring("COACH_NOSHOW_LATENCY_BASE"))
	})

	It("refuses a name that is not a commit's, and a commit with none before it", func() {
		repos.commitRecord(firstNoshowSpecRecord)

		_, named, namedErr := repos.fetchLatencyBase(repos.clone, "COACH_NOSHOW_LATENCY_BASE=--output=x")
		_, first, firstErr := repos.fetchLatencyBase(repos.clone, "GITHUB_ACTIONS=true")

		Expect(namedErr).To(HaveOccurred())
		Expect(named).To(ContainSubstring("not a commit SHA"))
		Expect(firstErr).To(HaveOccurred())
		Expect(first).To(ContainSubstring("no commit before"))
	})
})
