package osfs

import "os"

// A wasip1 build sees "/" as the separator on every host, so this experiment lets the host say it is Windows.
var hostSeparator = func() byte {
	if os.Getenv("NOSHOW_HOST_WINDOWS") == "1" {
		return '\\'
	}
	return os.PathSeparator
}()
