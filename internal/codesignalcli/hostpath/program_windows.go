package hostpath

import "os"

var executableSuffixes = []string{".exe", ".cmd", ".bat"}

func isProgram(name string) bool {
	info, err := os.Stat(name)
	return err == nil && !info.IsDir()
}
