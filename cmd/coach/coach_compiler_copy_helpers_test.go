package main

import (
	"context"
	"os"
	"path/filepath"
	"sync"

	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain/verifiedcompiler"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// fetchedCoachCache is a cache directory that holds coach's copy of the compiler, fetched once per process.
var fetchedCoachCache struct {
	once sync.Once
	dir  string
	err  error
}

// giveFetchedCompiler makes the caches under home hold coach's copy of each supported version, as after a first scan, for a spec whose
// environment has no network.
func giveFetchedCompiler(home string) {
	GinkgoHelper()
	if ensureRealTypeScriptCompilerAvailable() != "" {
		return
	}
	fetchedCoachCache.once.Do(func() {
		fetchedCoachCache.dir, fetchedCoachCache.err = os.MkdirTemp("", "coach-fetched-cache-*")
		for _, version := range tstoolchain.SupportedTypescriptVersions {
			if fetchedCoachCache.err == nil {
				_, fetchedCoachCache.err = verifiedcompiler.Ensure(context.Background(), version, "",
					filepath.Join(fetchedCoachCache.dir, "coach"))
			}
		}
	})
	Expect(fetchedCoachCache.err).NotTo(HaveOccurred())
	for _, caches := range []string{".cache", filepath.Join("Library", "Caches")} {
		Expect(os.MkdirAll(filepath.Join(home, caches), 0o755)).To(Succeed())
		Expect(os.Symlink(filepath.Join(fetchedCoachCache.dir, "coach"), filepath.Join(home, caches, "coach"))).To(Succeed())
	}
}

// primeUserCacheWithCompiler leaves the user's own cache as after a first scan. A spec that keeps this home can then get past
// compiler setup on a PATH with no npm, and reads no download notice whichever spec ran before it. With no network it does
// nothing, and the specs that need the compiler fail on their own.
func primeUserCacheWithCompiler() {
	if ensureRealTypeScriptCompilerAvailable() != "" {
		return
	}
	caches := []string{filepath.Join(os.Getenv("HOME"), ".cache")}
	if userCache, err := os.UserCacheDir(); err == nil && userCache != caches[0] {
		caches = append(caches, userCache)
	}
	for _, cache := range caches {
		for _, version := range tstoolchain.SupportedTypescriptVersions {
			if _, err := verifiedcompiler.Ensure(context.Background(), version, "", filepath.Join(cache, "coach")); err != nil {
				GinkgoWriter.Printf("coach's compiler cache was not primed: %v\n", err)
				return
			}
		}
	}
}

// ownCoachCompiler puts coach's copy of the compiler in a cache of this spec's own, which the scans it runs
// then use, for a spec that needs that copy broken. record makes coach accept the copy as it then is.
func ownCoachCompiler() (compiler verifiedcompiler.Materialized, record func()) {
	GinkgoHelper()
	cache := GinkgoT().TempDir()
	GinkgoT().Setenv("XDG_CACHE_HOME", cache)
	if userCache, err := os.UserCacheDir(); err != nil || userCache != cache {
		// macOS finds the cache under HOME and not through XDG_CACHE_HOME.
		GinkgoT().Setenv("HOME", cache)
	}
	userCache, err := os.UserCacheDir()
	Expect(err).NotTo(HaveOccurred())
	compiler, err = verifiedcompiler.Ensure(context.Background(), realTypescriptVersion(), "", filepath.Join(userCache, "coach"))
	Expect(err).NotTo(HaveOccurred())
	return compiler, func() {
		GinkgoHelper()
		Expect(verifiedcompiler.RecordFileDigests(filepath.Dir(filepath.Dir(compiler.CompilerDir)))).To(Succeed())
	}
}
