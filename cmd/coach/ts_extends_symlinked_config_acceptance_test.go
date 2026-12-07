package main

import (
	"fmt"
	"maps"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The project analysis reads the git tree, where a symlink is only its link text, so it reads nothing through one. Source
// scope labels files by the same configs, so a config it reaches through a committed symlink, by any route, has to be left
// unread too, or it labels files production that the project analysis does not list, or leaves a listed file unknown (#1166).
// A config whose extends runs into such a link is not read by the analysis either, so the files only it would select read
// unknown, as files under a config that cannot be read do (#1193's ruling, #1189).
var _ = Describe("coach codesignal labels files by a config only as the project analysis reads it, through no symlink (#1166)", func() {
	// scopes commits files, makes each symlinks entry a committed symlink, and returns the source_scope of the two files.
	scopes := func(files map[string]string, symlinks map[string]string, labelled ...string) map[string]string {
		GinkgoHelper()
		all := maps.Clone(files)
		for index, path := range labelled {
			all[path] = fmt.Sprintf(sourceScopeFileBody, index+1)
		}
		for path := range symlinks {
			if _, exists := all[path]; !exists {
				all[path] = "placeholder, replaced by a symlink\n"
			}
		}
		repo := newTempGitRepo()
		commitFiles(repo, all)
		for path, target := range symlinks {
			typechangeFileToSymlink(repo, path, target)
		}
		report, _ := runCoachCodesignalBaseline(repo)
		found := map[string]string{}
		for _, signal := range report.Signals {
			found[signal.Path] = signal.SourceScope
		}
		return found
	}

	fieldFiles := func(field string) map[string]string {
		return map[string]string{
			"pkg/tsconfig.json":       `{"extends":"."}`,
			"pkg/tsconfig.base.json":  `{"include":["src"]}`,
			"pkg/package.json":        `{"tsconfig":"` + field + `"}`,
			"real/package.json":       `{"tsconfig":"./tsconfig.base.json"}`,
			"real/tsconfig.base.json": `{"include":["src"]}`,
		}
	}

	It("reads the config a package.json field names when nothing on the way is a symlink (control)", func() {
		found := scopes(fieldFiles("./tsconfig.base.json"), nil, "pkg/src/a.ts", "pkg/other/b.ts")

		Expect(found).To(Equal(map[string]string{"pkg/src/a.ts": "production", "pkg/other/b.ts": "unknown"}))
	})

	DescribeTable("leaves the config unread, so the files only it would select read unknown",
		func(field string, symlinks map[string]string) {
			found := scopes(fieldFiles(field), symlinks, "pkg/src/a.ts", "pkg/other/b.ts")

			Expect(found).To(Equal(map[string]string{"pkg/src/a.ts": "unknown", "pkg/other/b.ts": "unknown"}))
		},
		Entry("a package.json that is a symlink to another package.json", "./tsconfig.base.json", map[string]string{"pkg/package.json": "../real/package.json"}),
		Entry("a field whose target is a symlink to a config", "./tsconfig.base.json", map[string]string{"pkg/tsconfig.base.json": "../real/tsconfig.base.json"}),
		Entry("a field whose path goes through a symlinked directory", "./linkdir/tsconfig.base.json", map[string]string{"pkg/linkdir": "../real"}),
	)

	It("leaves the parent directory's tsconfig.json unread when it is a symlink, as it does a field's target", func() {
		found := scopes(map[string]string{
			"pkg/app/tsconfig.json": `{"extends":".."}`,
			"pkg/tsconfig.json":     "{}",
			"real/tsconfig.json":    `{"include":["../pkg/app/src"]}`,
		}, map[string]string{"pkg/tsconfig.json": "../real/tsconfig.json"}, "pkg/app/src/a.ts", "pkg/app/other/b.ts")

		Expect(found).To(Equal(map[string]string{"pkg/app/src/a.ts": "production", "pkg/app/other/b.ts": "unknown"}), "a.ts is selected by real/tsconfig.json's own include")
	})
	// An app config that extends its parent directory reads the directory's package.json field first. When the field's target
	// is a symlink the sidecar stops there, so the app config inherits nothing; falling back to the parent's own
	// tsconfig.json instead would hand the app config that config's include.
	It("stops at a field target that is a symlink and does not fall back to the directory's own tsconfig.json", func() {
		found := scopes(map[string]string{
			"pkg/tsconfig.json":       `{"include":["app/src"]}`,
			"pkg/package.json":        `{"tsconfig":"./tsconfig.base.json"}`,
			"pkg/app/tsconfig.json":   `{"extends":".."}`,
			"real/tsconfig.base.json": `{"include":["app/src"]}`,
		}, map[string]string{"pkg/tsconfig.base.json": "../real/tsconfig.base.json"}, "pkg/app/src/a.ts", "pkg/app/other/b.ts")

		Expect(found).To(Equal(map[string]string{"pkg/app/src/a.ts": "production", "pkg/app/other/b.ts": "unknown"}), "a.ts is selected by pkg/tsconfig.json's own include")
	})
})
