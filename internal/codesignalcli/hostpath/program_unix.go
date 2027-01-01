//go:build !windows

package hostpath

import "os"

const executableSuffix = ""

func isProgram(name string) bool {
	info, err := os.Stat(name)
	return err == nil && !info.IsDir() && info.Mode().Perm()&0o111 != 0
}
