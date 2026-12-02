package main

import (
	"fmt"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// An extends of "." reads the package.json of the directory it names. A package.json that a committed symlink points at
// a file outside the repository is not read: the scan is not allowed to see the host's files, whatever they say (#1166).
var _ = Describe("coach codesignal labels a file by a package.json tsconfig field only from inside the repository (#1166)", func() {
	It("ignores a package.json that is a symlink to a file outside the repository", func() {
		outside := filepath.Join(GinkgoT().TempDir(), "package.json")
		Expect(os.WriteFile(outside, []byte(`{"tsconfig":"./tsconfig.base.json"}`), 0o644)).To(Succeed())

		repo := newTempGitRepo()
		commitFiles(repo, map[string]string{
			"pkg/tsconfig.json":      `{"extends":"."}`,
			"pkg/tsconfig.base.json": `{"include":["src"]}`,
			"pkg/package.json":       "{}",
			"pkg/src/a.ts":           fmt.Sprintf(sourceScopeFileBody, 1),
			"pkg/other/b.ts":         fmt.Sprintf(sourceScopeFileBody, 2),
		})
		typechangeFileToSymlink(repo, "pkg/package.json", outside)

		report, _ := runCoachCodesignalBaseline(repo)

		// Read, the outside file would select a.ts alone; refused, it leaves pkg/tsconfig.json unread, so neither file is
		// production (#1193's ruling).
		expectSourceScopes(report, map[string]string{"pkg/src/a.ts": "O", "pkg/other/b.ts": "O"})
	})
})
