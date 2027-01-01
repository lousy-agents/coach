package reviewtasks

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Hashes fixes a set of tasks: Tasks covers everything outside the key/ directories, and Keys everything inside them.
type Hashes struct {
	Tasks string `json:"tasks_sha256"`
	Keys  string `json:"keys_sha256"`
}

// HashSet hashes the tasks in the order given, by path, executable bit and content.
func HashSet(tasks []Task) (Hashes, error) {
	visible, keys := sha256.New(), sha256.New()
	for _, task := range tasks {
		err := filepath.WalkDir(task.Dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			relative, err := filepath.Rel(task.Dir, path)
			if err != nil {
				return err
			}
			line, err := fileLine(task.ID, path, filepath.ToSlash(relative))
			if err != nil {
				return err
			}
			into := visible
			if strings.HasPrefix(filepath.ToSlash(relative), "key/") {
				into = keys
			}
			_, err = into.Write([]byte(line))
			return err
		})
		if err != nil {
			return Hashes{}, err
		}
	}
	return Hashes{Tasks: hex.EncodeToString(visible.Sum(nil)), Keys: hex.EncodeToString(keys.Sum(nil))}, nil
}

func fileLine(id, path, name string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s is not a regular file", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s %s %t %x\n", id, name, info.Mode()&0o111 != 0, sha256.Sum256(data)), nil
}
