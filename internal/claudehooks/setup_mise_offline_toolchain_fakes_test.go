package claudehooks

import (
	"fmt"
	"os"
	"path/filepath"

	. "github.com/onsi/gomega"
)

// goTree writes a Go installation at dir whose go reports version, the way a
// real one does: GOROOT echoes an inherited GOROOT, and a GOTOOLCHAIN other
// than local switches to that release.
func goTree(dir, version string) {
	Expect(os.MkdirAll(filepath.Join(dir, "bin"), 0755)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(dir, "bin", "go"), []byte(`#!/bin/sh
[ "$1" = "env" ] || exit 1
if [ -n "${GOROOT:-}" ] && [ ! -d "$GOROOT" ]; then
  echo "go: cannot find GOROOT directory: $GOROOT" >&2
  exit 2
fi
case "$2" in
  GOVERSION)
    case "${GOTOOLCHAIN:-}" in
      ""|local|auto) echo "go`+version+`" ;;
      *) echo "$GOTOOLCHAIN" ;;
    esac ;;
  GOROOT) echo "${GOROOT:-`+dir+`}" ;;
  *) exit 1 ;;
esac
`), 0755)).To(Succeed())
}

// toolchain adds a Go release the fake toolchain switch can resolve, reporting
// reportedVersion (normally the release itself).
func (o offlineHook) toolchain(release, reportedVersion string) string {
	dir := filepath.Join(o.toolchains, "go"+release)
	goTree(dir, reportedVersion)
	return dir
}

// imageGo puts a go on PATH that is release imageRelease: GOTOOLCHAIN=go<v>
// resolves through the toolchain set, and an inherited GOROOT is echoed back.
func (o offlineHook) imageGo(imageRelease string) {
	imageRoot := o.toolchain(imageRelease, imageRelease)
	o.writeBin("go", `#!/bin/sh
[ "$1" = "env" ] || exit 1
[ "$2" = "GOROOT" ] || exit 1
if [ -n "${GOROOT:-}" ]; then echo "$GOROOT"; exit 0; fi
case "${GOTOOLCHAIN:-}" in
  go*)
    if [ -d "`+o.toolchains+`/$GOTOOLCHAIN" ]; then echo "`+o.toolchains+`/$GOTOOLCHAIN"; exit 0; fi
    echo "go: download $GOTOOLCHAIN: forbidden" >&2
    exit 1 ;;
esac
echo "`+imageRoot+`"
`)
}

// toolTree writes an installation at root whose binary reports version: Go as a
// full tree, pnpm the way mise's aqua backend leaves it (the binary at the
// root, no bin folder), and anything else with its binary in bin.
func toolTree(root, tool, version string) {
	if tool == "go" {
		goTree(root, version)
		return
	}
	dir := filepath.Join(root, "bin")
	if tool == "pnpm" {
		dir = root
	}
	Expect(os.MkdirAll(dir, 0755)).To(Succeed())
	Expect(os.WriteFile(filepath.Join(dir, tool),
		[]byte(fmt.Sprintf("#!/bin/sh\necho %s\n", version)), 0755)).To(Succeed())
}
