package initrepo

import (
	"encoding/json"
	"io/fs"
	"path"
	"strings"
)

// declarations is what the committed configuration files say about the names that code can import.
type declarations struct {
	// manifests is every package.json by its directory, the root's and unnamed ones included.
	manifests map[string]nameTable
	// tsconfigs is the content of every tsconfig file by its path.
	tsconfigs map[string][]byte
}

type nameTable struct {
	Dependencies         map[string]string `json:"dependencies"`
	DevDependencies      map[string]string `json:"devDependencies"`
	PeerDependencies     map[string]string `json:"peerDependencies"`
	OptionalDependencies map[string]string `json:"optionalDependencies"`
	Imports              map[string]any    `json:"imports"`
}

// dependencies is each name the manifest depends on, with the specification it gives.
func (t nameTable) dependencies() map[string]string {
	all := map[string]string{}
	for _, group := range []map[string]string{t.PeerDependencies, t.OptionalDependencies, t.DevDependencies, t.Dependencies} {
		for name, spec := range group {
			all[name] = spec
		}
	}
	return all
}

func readDeclarations(snapshot fs.FS) (declarations, error) {
	read := declarations{manifests: map[string]nameTable{}, tsconfigs: map[string][]byte{}}
	err := fs.WalkDir(snapshot, ".", func(file string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() {
			return skipDependencies(entry, walkErr)
		}
		read.add(snapshot, file, entry.Name())
		return nil
	})
	return read, err
}

func skipDependencies(entry fs.DirEntry, walkErr error) error {
	if walkErr == nil && entry.Name() == "node_modules" {
		return fs.SkipDir
	}
	return walkErr
}

// add keeps a file that declares names. One that cannot be read or parsed declares none.
func (r declarations) add(snapshot fs.FS, file, name string) {
	isTSConfig := strings.HasPrefix(name, "tsconfig") && path.Ext(name) == ".json"
	if name != "package.json" && !isTSConfig {
		return
	}
	content, err := fs.ReadFile(snapshot, file)
	if err != nil {
		return
	}
	if isTSConfig {
		r.tsconfigs[file] = content
		return
	}
	var table nameTable
	if json.Unmarshal(content, &table) == nil {
		r.manifests[path.Dir(file)] = table
	}
}
