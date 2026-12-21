package doctor_test

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// gitAtLeast reports whether the git on PATH is at least major.minor.
func (s stagedRepo) gitAtLeast(major, minor int) bool {
	out, err := s.gitCommand("version").Output()
	Expect(err).NotTo(HaveOccurred())
	var got [2]int
	_, err = fmt.Sscanf(strings.TrimPrefix(strings.TrimSpace(string(out)), "git version "), "%d.%d", &got[0], &got[1])
	Expect(err).NotTo(HaveOccurred(), string(out))
	return got[0] > major || (got[0] == major && got[1] >= minor)
}

var _ = Describe("The built-in git-ignore matcher where git versions disagree", func() {
	It("follows git 2.52 and later where a literal start runs straight into **, which git 2.43 to 2.51 matched across folders", func() {
		repo := rootIgnore("a**/b\n", "ab/b", "ax/y/b", "a/b")
		modern, older := []string{"a/b", "ab/b"}, []string{"a/b", "ab", "ab/b", "ax/y/b"}
		staged := stageIgnoreRepo(repo)
		paths := repoPaths(repo.tree)

		gitSays := slices.Sorted(maps.Keys(staged.gitIgnored(paths)))
		libSays := []string{}
		for _, p := range paths {
			if doctor.AncestorIgnored(repo.tree, doctor.IgnoreInput{}, p, isRepoDir(repo.tree, p)) {
				libSays = append(libSays, p)
			}
		}

		Expect(libSays).To(Equal(modern))
		if staged.gitAtLeast(2, 52) {
			Expect(gitSays).To(Equal(modern), "git 2.52 or later")
		} else {
			Expect(gitSays).To(Equal(older), "git before 2.52")
		}
	})
})
