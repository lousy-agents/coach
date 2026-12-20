package claudehooks

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	. "github.com/onsi/gomega"
)

// offlineHook is a hookEnv whose fake mise, go and npm behave like the cloud
// network: mise cannot download Go, pnpm or bun, Go toolchains resolve only
// from a local set, and npm installs into the prefix it is given.
type offlineHook struct {
	hookEnv
	miseLog, npmLog, links, installs, toolchains string
}

// miseBehavior sets how the fake mise answers. bareInstall is "ok", "fail",
// "until-filled" (fails until a link exists) or "needs-alias" (fails unless
// the pnpm backend alias exists in mise's default config folder).
// failLinks names the tool@pin links that fail.
type miseBehavior struct {
	bareInstall string
	failLinks   []string
}

const offlinePinsToml = `min_version = "2026.7.7"
[tools]
go = "1.26.5"
node = "24"
pnpm = "10.34.10"
bun = "1.5.0"
`

func newOfflineHook(miseToml string) offlineHook {
	o := offlineHook{hookEnv: newHookEnv(miseToml)}
	o.miseLog = filepath.Join(o.tmp, "mise-log")
	o.npmLog = filepath.Join(o.tmp, "npm-log")
	o.links = filepath.Join(o.tmp, "mise-links")
	o.installs = filepath.Join(o.tmp, "mise-installs")
	o.toolchains = filepath.Join(o.tmp, "toolchains")
	Expect(os.MkdirAll(o.toolchains, 0755)).To(Succeed())
	Expect(os.MkdirAll(o.installs, 0755)).To(Succeed())
	o.writeBin("npm", o.fakeNpm(""))
	o.setMise(miseBehavior{bareInstall: "fail"})
	return o
}

// setMise writes a fake mise that keeps installs the way mise does: `where
// tool@pin` prints <installs>/<tool>/<pin>, and `link` makes that path a
// symlink, refusing an existing one unless -f is given, as mise does.
func (o offlineHook) setMise(b miseBehavior) {
	failing := strings.Join(b.failLinks, " ")
	o.writeBin("mise", `#!/bin/sh
echo "$*" >> `+o.miseLog+`
case "$1" in
  --version) echo "2026.7.7"; exit 0 ;;
  where)
    d="`+o.installs+`/${2%@*}/${2##*@}"
    if [ -e "$d" ] || [ -L "$d" ]; then echo "$d"; exit 0; fi
    exit 1 ;;
  link)
    shift
    force=""
    if [ "$1" = "-f" ]; then force=1; shift; fi
    for f in `+failing+`; do [ "$f" = "$1" ] && exit 1; done
    d="`+o.installs+`/${1%@*}/${1##*@}"
    if { [ -e "$d" ] || [ -L "$d" ]; } && [ -z "$force" ]; then
      echo "mise ERROR Tool version $1 already exists, use --force to overwrite" >&2
      exit 1
    fi
    rm -rf "$d"
    mkdir -p "$(dirname "$d")"
    ln -s "$2" "$d"
    echo "$1 $2" >> `+o.links+`
    exit 0 ;;
  install)
    [ "$#" -gt 1 ] && exit 0
    case "`+b.bareInstall+`" in
      ok) exit 0 ;;
      until-filled) [ -s `+o.links+` ] && exit 0; exit 1 ;;
      needs-alias) [ -f `+o.pnpmAliasFile()+` ] && exit 0; exit 1 ;;
      *) exit 1 ;;
    esac ;;
  bin-paths) echo "`+o.localBin+`"; exit 0 ;;
esac
exit 0
`)
}

// preinstall records tool@pin as installed by mise itself: a real folder in
// mise's installs, laid out as mise lays out that tool.
func (o offlineHook) preinstall(tool, pin, version string) {
	toolTree(filepath.Join(o.installs, tool, pin), tool, version)
}

// prelink records tool@pin as an earlier `mise link` to a tree with its binary
// in bin, the shape this hook links.
func (o offlineHook) prelink(tool, pin, version string) {
	target := filepath.Join(o.tmp, "linked", tool+"-"+version)
	if tool == "go" {
		goTree(target, version)
	} else {
		Expect(os.MkdirAll(filepath.Join(target, "bin"), 0755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(target, "bin", tool),
			[]byte(fmt.Sprintf("#!/bin/sh\necho %s\n", version)), 0755)).To(Succeed())
	}
	Expect(os.MkdirAll(filepath.Join(o.installs, tool), 0755)).To(Succeed())
	Expect(os.Symlink(target, filepath.Join(o.installs, tool, pin))).To(Succeed())
}

// forgetLinks drops every link, as a fresh mise data folder would, while the
// fallback folders stay.
func (o offlineHook) forgetLinks() {
	Expect(os.WriteFile(o.links, nil, 0644)).To(Succeed())
	Expect(os.RemoveAll(o.installs)).To(Succeed())
	Expect(os.MkdirAll(o.installs, 0755)).To(Succeed())
}

// pnpmAliasFile is where the hook points mise's pnpm at the npm backend when
// neither MISE_CONFIG_DIR nor XDG_CONFIG_HOME is set.
func (o offlineHook) pnpmAliasFile() string {
	return filepath.Join(o.home, ".config", "mise", "conf.d", "coach-cloud-pnpm.toml")
}

func (o offlineHook) bareInstalls() int {
	count := 0
	for _, line := range nonEmptyLines(readLog(o.miseLog)) {
		if line == "install" {
			count++
		}
	}
	return count
}

func (o offlineHook) linkLines() []string {
	return nonEmptyLines(readLog(o.links))
}

// installLinkSequence reduces the mise log to the order of bare installs and
// links, with repeats folded, such as install, link, install.
func (o offlineHook) installLinkSequence() []string {
	var steps []string
	for _, line := range nonEmptyLines(readLog(o.miseLog)) {
		if line == "install" || strings.HasPrefix(line, "link ") {
			steps = append(steps, strings.Fields(line)[0])
		}
	}
	return slices.Compact(steps)
}

func (o offlineHook) fallbackRoot(tool, version string) string {
	return filepath.Join(o.home, ".local", "share", "mise-npm-fallback", tool, version)
}

func nonEmptyLines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) != "" {
			out = append(out, l)
		}
	}
	return out
}

func readLog(path string) string {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return ""
	}
	Expect(err).NotTo(HaveOccurred())
	return string(data)
}
