package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/gomega"
)

const reactRouterScaffoldVersion = "8.5.3"

const reactRouterScaffoldDirectory = scaffoldRoot + "/create-react-router-" + reactRouterScaffoldVersion + "-default"

// reactRouterScaffoldSources is the TypeScript the scaffold lists, by hand from its tsconfig.json (include **/*, .server and
// .client directories, and .react-router/types/**/*) and its files: the root route, the route table, the home route, the welcome
// component, and the two config files. The generated .react-router/types are not in a user's git (the scaffold's own
// .gitignore hides them) and are counted separately below.
var reactRouterScaffoldSources = []string{"app/root.tsx", "app/routes.ts", "app/routes/home.tsx", "app/welcome/welcome.tsx", "react-router.config.ts", "vite.config.ts"}

// reactRouterTypegenFiles is what `react-router typegen` writes under .react-router/types for this scaffold: the +types of the
// two routes, the route table's types, and the server build's declaration file.
var reactRouterTypegenFiles = []string{
	".react-router/types/+routes.ts",
	".react-router/types/+server-build.d.ts",
	".react-router/types/app/+types/root.ts",
	".react-router/types/app/routes/+types/home.ts",
}

const reactRouterRootsPolicy = nextRootsPolicy

const reactRouterAppLayerPolicy = nextAppLayerPolicy

const reactRouterLayersPolicy = nextLayersPolicy

func readReactRouterScaffoldManifest() scaffoldManifest {
	data, err := os.ReadFile(filepath.Join(reactRouterScaffoldDirectory, "manifest.json"))
	Expect(err).NotTo(HaveOccurred(), "the committed React Router scaffold has a manifest")
	var manifest scaffoldManifest
	Expect(json.Unmarshal(data, &manifest)).To(Succeed())
	return manifest
}

// reactRouterScaffoldRepo commits the scaffold with the policy and the extra files, and installs no compiler. The scaffold's
// own .gitignore hides /.react-router/, where typegen writes the +types files, so a user's repository does not track them:
// withTypegen force-adds the pinned typegen output, as a user who tracked it would.
func reactRouterScaffoldRepo(policy string, extra map[string]string, withTypegen bool) string {
	files := scaffoldFiles(reactRouterScaffoldDirectory)
	Expect(files[".gitignore"]).To(ContainSubstring("/.react-router/"), "the omission below is the scaffold's own")
	typegen := map[string]string{}
	for name, contents := range files {
		if strings.HasPrefix(name, ".react-router/") {
			typegen[name] = contents
			delete(files, name)
		}
	}
	files[coachConfigPath] = policy
	for name, contents := range extra {
		files[name] = contents
	}
	repo := newTempGitRepo()
	commitFiles(repo, files)
	if withTypegen {
		for name, contents := range typegen {
			path := filepath.Join(repo, name)
			Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
			Expect(os.WriteFile(path, []byte(contents), 0o644)).To(Succeed())
		}
		runGitInRepo(repo, "add", "-f", "--", ".react-router")
		runGitInRepo(repo, "commit", "-q", "-m", "track the typegen output")
	}
	return repo
}
