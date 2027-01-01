//go:build !windows

package hostpath

import "os"

var executableSuffixes = []string{""}

func isProgram(name string) bool {
	info, err := os.Stat(name)
	return err == nil && !info.IsDir() && info.Mode().Perm()&0o111 != 0
}
