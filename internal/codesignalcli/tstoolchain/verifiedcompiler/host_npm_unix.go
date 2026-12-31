//go:build !windows

package verifiedcompiler

import "os"

const npmExecutableName = "npm"

func executable(info os.FileInfo) bool { return info.Mode()&0o111 != 0 }
