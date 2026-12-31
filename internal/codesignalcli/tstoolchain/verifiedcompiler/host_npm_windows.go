//go:build windows

package verifiedcompiler

import "os"

const npmExecutableName = "npm.cmd"

func executable(os.FileInfo) bool { return true }
