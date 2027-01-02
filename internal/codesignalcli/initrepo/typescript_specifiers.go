package initrepo

import (
	"path"
	"slices"
	"strings"
)

// nodeModules are the modules Node supplies that can be imported with no "node:" prefix.
var nodeModules = []string{"assert", "async_hooks", "buffer", "child_process", "cluster", "console", "constants",
	"crypto", "dgram", "diagnostics_channel", "dns", "domain", "events", "fs", "http", "http2", "https", "inspector",
	"module", "net", "os", "path", "perf_hooks", "process", "punycode", "querystring", "readline", "repl", "stream",
	"string_decoder", "sys", "timers", "tls", "trace_events", "tty", "url", "util", "v8", "vm", "wasi",
	"worker_threads", "zlib"}

// suppliedElsewhere is whether a specifier names a module of a runtime, or a dependency that a manifest at or above
// dir takes from outside the repository.
func (r declarations) suppliedElsewhere(dir, specifier string) bool {
	if scheme, _, found := strings.Cut(specifier, ":"); found {
		return slices.Contains([]string{"node", "bun", "cloudflare"}, scheme)
	}
	name := dependencyName(specifier)
	if slices.Contains(nodeModules, name) {
		return true
	}
	for {
		if spec, ok := declaredSpec(r.manifests[dir].dependencies(), name); ok {
			return !withinRepository(spec)
		}
		if dir == "." {
			return false
		}
		dir = path.Dir(dir)
	}
}

// declaredSpec is the specification a manifest gives a dependency, or its types.
func declaredSpec(dependencies map[string]string, name string) (string, bool) {
	if spec, ok := dependencies[name]; ok {
		return spec, true
	}
	spec, ok := dependencies["@types/"+strings.Replace(strings.TrimPrefix(name, "@"), "/", "__", 1)]
	return spec, ok
}

// dependencyName is the part of a bare specifier that a manifest lists.
func dependencyName(specifier string) string {
	segments := strings.SplitN(specifier, "/", 3)
	if strings.HasPrefix(specifier, "@") && len(segments) > 1 {
		return segments[0] + "/" + segments[1]
	}
	return segments[0]
}

func withinRepository(spec string) bool {
	protocol, _, _ := strings.Cut(spec, ":")
	return slices.Contains([]string{"workspace", "file", "link", "portal"}, protocol)
}
