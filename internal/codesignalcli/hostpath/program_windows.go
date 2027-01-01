package hostpath

import "os"

const executableSuffix = ".exe"

func isProgram(name string) bool {
	info, err := os.Stat(name)
	return err == nil && !info.IsDir()
}
