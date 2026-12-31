package releasetests

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const olderVersion = "0.0.1"

// slowNpmRegistry serves one version of coach for this machine the way npm's network does: a package can show up late,
// and npm may keep each answer for five minutes. Every read of the main package's document starts a new try.
type slowNpmRegistry struct {
	folder, version, platformPackage string

	mutex sync.Mutex
	tries int
	// late names the package whose version is missing in the first try. With lateFile, the document is there but its
	// tarball is not.
	late     string
	lateFile bool
	// unknown makes npm not know the late package at all, instead of an older version of it.
	unknown bool
	// foreign names the package whose tarball holds other content than its document says, in the first try.
	foreign string
	// refused is the status that the platform package's tarball gets in every try.
	refused int
}

func startSlowNpmRegistry(version, platformPackage string) (*slowNpmRegistry, target) {
	GinkgoHelper()
	registry := &slowNpmRegistry{folder: packagesOf(version), version: version, platformPackage: platformPackage}
	writeCoachThatNeeds(platformPackage, registry.folder, version)
	server := httptest.NewServer(http.HandlerFunc(registry.answer))
	DeferCleanup(server.Close)
	return registry, targetAt(server.URL+"/", "a-token")
}

func (registry *slowNpmRegistry) answer(response http.ResponseWriter, request *http.Request) {
	defer GinkgoRecover()
	registry.mutex.Lock()
	defer registry.mutex.Unlock()
	response.Header().Set("Cache-Control", "public, max-age=300")
	path, _ := url.PathUnescape(request.URL.EscapedPath())
	name, _, isFile := strings.Cut(strings.TrimPrefix(path, "/"), "/-/")
	if name == mainPackage && !isFile {
		registry.tries++
	}
	missing := name == registry.late && registry.tries < 2
	switch {
	case name != mainPackage && name != registry.platformPackage:
		// npm also asks for itself, to say that a newer npm exists.
		reply(response, http.StatusNotFound, map[string]string{"error": "not found"})
	case isFile && name == registry.platformPackage && registry.refused != 0:
		reply(response, registry.refused, map[string]string{"error": "refused"})
	case isFile && missing && registry.lateFile, !isFile && missing && registry.unknown:
		reply(response, http.StatusNotFound, map[string]string{"error": "not found"})
	case isFile:
		content := tarballOf(registry.folder, name, registry.version)
		if name == registry.foreign && registry.tries < 2 {
			content = tarballOf(packagesOf(olderVersion), name, olderVersion)
		}
		body, err := os.ReadFile(content)
		Expect(err).NotTo(HaveOccurred())
		_, _ = response.Write(body)
	default:
		shown := registry.version
		if missing && !registry.lateFile {
			shown = olderVersion
		}
		registry.describe(response, "http://"+request.Host, name, shown)
	}
}

func (registry *slowNpmRegistry) describe(response http.ResponseWriter, address, name, shown string) {
	manifest := map[string]any{
		"name": name, "version": shown,
		"dist": map[string]string{
			"tarball":   address + "/" + name + "/-/coach.tgz",
			"integrity": integrityOf(registry.folder, name, registry.version),
		},
	}
	if name == mainPackage {
		manifest["bin"] = map[string]string{"coach": "coach.js"}
		manifest["optionalDependencies"] = map[string]string{registry.platformPackage: registry.version}
	}
	reply(response, http.StatusOK, map[string]any{
		"name": name, "dist-tags": map[string]string{"latest": shown}, "versions": map[string]any{shown: manifest},
	})
}
