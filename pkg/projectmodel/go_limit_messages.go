package projectmodel

import (
	"fmt"
	"strconv"
)

const noSettingRaisesTheLimit = "No setting or command raises this limit, and file-local results are not affected."

func manifestStopMessage(limit int) string {
	return discoveryStopMessage(grouped(int64(limit)) + " go.mod and go.work files")
}

func manifestByteStopMessage(limit int64) string {
	return discoveryStopMessage(byteSize(limit) + " of go.mod and go.work content")
}

func walkStopMessage(limit int) string {
	return discoveryStopMessage(grouped(int64(limit)) + " files and directories")
}

// discoveryStopMessage offers no narrowing: discovery walks the whole snapshot whatever the policy's roots are.
func discoveryStopMessage(over string) string {
	return fmt.Sprintf("module discovery stopped at its limit: the repository has more than %s, so some modules may be missing. %s", over, noSettingRaisesTheLimit)
}

func byteSize(n int64) string {
	if n >= 1<<20 && n%(1<<20) == 0 {
		return grouped(n>>20) + " MiB"
	}
	return grouped(n) + " bytes"
}

// grouped writes a non-negative count with thousands separators.
func grouped(n int64) string {
	digits := strconv.FormatInt(n, 10)
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "," + digits[i:]
	}
	return digits
}
