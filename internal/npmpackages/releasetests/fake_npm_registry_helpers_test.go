package releasetests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"

	. "github.com/onsi/ginkgo/v2"
)

// fakeNpmRegistry can do what npm does at times and Verdaccio never does: take a package and show it only later, refuse
// one of six, and have trouble. npm documents no words for a version that exists, so a spec can choose the answer.
type fakeNpmRegistry struct {
	url string

	mutex     sync.Mutex
	published map[string]map[string]string
	hidden    map[string]map[string]string
	tags      map[string]map[string]string
	writes    []string

	// hides makes the registry take packages without showing them. With slow, it shows one at the second look of a script.
	hides        bool
	slow         bool
	looked       map[string]bool
	refused      string
	refusal      refusal
	existsAnswer refusal
	// troubles are the answers to the next reads of a package, before the registry works again.
	troubles []int
	// staleTags is what a package's document still says about its tags after they moved.
	staleTags map[string]string
}

type refusal struct {
	status int
	reason string
}

func startFakeNpmRegistry() *fakeNpmRegistry {
	fake := &fakeNpmRegistry{
		published: map[string]map[string]string{},
		hidden:    map[string]map[string]string{},
		looked:    map[string]bool{},
		tags:      map[string]map[string]string{},

		refusal:      refusal{http.StatusUnauthorized, "this workflow may not publish the package"},
		existsAnswer: refusal{http.StatusForbidden, "You cannot publish over the previously published versions: 1.2.3."},
	}
	server := httptest.NewServer(http.HandlerFunc(fake.answer))
	DeferCleanup(server.Close)
	fake.url = server.URL + "/"
	return fake
}

func reply(response http.ResponseWriter, status int, body any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(body)
}

func (fake *fakeNpmRegistry) answer(response http.ResponseWriter, request *http.Request) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	path, _ := url.PathUnescape(request.URL.EscapedPath())
	if rest, found := strings.CutPrefix(path, "/-/package/"); found {
		name, tag, _ := strings.Cut(rest, "/dist-tags")
		fake.answerTags(response, request, name, strings.TrimPrefix(tag, "/"))
		return
	}
	if len(fake.troubles) > 0 {
		// Not JSON, like the page of a proxy in front of the registry.
		response.WriteHeader(fake.troubles[0])
		_, _ = response.Write([]byte("<html>try again</html>"))
		fake.troubles = fake.troubles[1:]
		return
	}
	name := strings.TrimPrefix(path, "/")
	if request.Method == http.MethodPut {
		fake.take(response, request, name)
		return
	}
	if fake.slow && !strings.HasPrefix(request.UserAgent(), "npm/") && len(fake.hidden[name]) > 0 {
		if fake.looked[name] {
			fake.reveal(name)
		}
		fake.looked[name] = true
	}
	if request.Method != http.MethodGet || len(fake.published[name]) == 0 {
		reply(response, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	versions := map[string]any{}
	for version, integrity := range fake.published[name] {
		versions[version] = map[string]any{"name": name, "version": version, "dist": map[string]string{"integrity": integrity}}
	}
	tags := fake.tags[name]
	if fake.staleTags != nil {
		tags = fake.staleTags
	}
	reply(response, http.StatusOK, map[string]any{"name": name, "dist-tags": tags, "versions": versions})
}

func (fake *fakeNpmRegistry) take(response http.ResponseWriter, request *http.Request, name string) {
	var body struct {
		DistTags map[string]string `json:"dist-tags"`
		Versions map[string]struct {
			Dist struct{ Integrity string }
		}
	}
	if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
		reply(response, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if name == fake.refused {
		reply(response, fake.refusal.status, map[string]string{"error": fake.refusal.reason})
		return
	}
	for version, manifest := range body.Versions {
		_, public := fake.published[name][version]
		_, hidden := fake.hidden[name][version]
		if public || hidden {
			reply(response, fake.existsAnswer.status, map[string]string{"error": fake.existsAnswer.reason})
			return
		}
		if fake.hides {
			put(fake.hidden, name, version, manifest.Dist.Integrity)
		} else {
			put(fake.published, name, version, manifest.Dist.Integrity)
		}
		for tag := range body.DistTags {
			fake.writes = append(fake.writes, "publish "+name+"@"+version+" as "+tag)
		}
	}
	reply(response, http.StatusOK, map[string]bool{"ok": true})
}

func (fake *fakeNpmRegistry) answerTags(response http.ResponseWriter, request *http.Request, name, tag string) {
	if request.Method != http.MethodPut {
		reply(response, http.StatusOK, fake.tags[name])
		return
	}
	var version string
	_ = json.NewDecoder(request.Body).Decode(&version)
	put(fake.tags, name, tag, version)
	fake.writes = append(fake.writes, "tag "+name+"@"+version+" as "+tag)
	reply(response, http.StatusOK, map[string]bool{"ok": true})
}

func put(table map[string]map[string]string, name, key, value string) {
	if table[name] == nil {
		table[name] = map[string]string{}
	}
	table[name][key] = value
}

func (fake *fakeNpmRegistry) publish(name, version, integrity string) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	put(fake.published, name, version, integrity)
}

func (fake *fakeNpmRegistry) setTag(name, tag, version string) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	put(fake.tags, name, tag, version)
}

func (fake *fakeNpmRegistry) reveal(name string) {
	for version, integrity := range fake.hidden[name] {
		put(fake.published, name, version, integrity)
	}
}

func (fake *fakeNpmRegistry) recorded() []string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return append([]string{}, fake.writes...)
}
