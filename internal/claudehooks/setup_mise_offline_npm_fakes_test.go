package claudehooks

import "strings"

// fakeNpm answers `npm view <spec> version --json` from the registry below and
// installs a package by writing the binary a real install would leave. mode is
// "" (normal), "fail" (install exits 1), "no-binary" (install exits 0 and
// writes nothing), "wrong-version" (the binary reports 0.0.1) or "off-pin-view"
// (the registry answers pnpm@10 with 9.15.0).
func (o offlineHook) fakeNpm(mode string) string {
	return `#!/bin/sh
echo "$*" >> ` + o.npmLog + `
case "$1" in
  view)
    case "$2" in
      pnpm@10) [ "` + mode + `" = "off-pin-view" ] && echo '"9.15.0"' || echo '"10.34.10"' ;;
      bun@1) printf '[\n  "1.4.5",\n  "1.5.0"\n]\n' ;;
      *) exit 1 ;;
    esac
    exit 0 ;;
  install)
    prefix=""; pkg=""
    while [ "$#" -gt 0 ]; do
      case "$1" in
        --prefix) prefix="$2"; shift 2 ;;
        -*|install) shift ;;
        *) pkg="$1"; shift ;;
      esac
    done
    [ "` + mode + `" = "fail" ] && exit 1
    [ "` + mode + `" = "no-binary" ] && exit 0
    name="${pkg%@*}"; ver="${pkg##*@}"
    [ "` + mode + `" = "wrong-version" ] && ver="0.0.1"
    case "$name" in
      pnpm) d="$prefix/bin"; b=pnpm ;;
      @oven/bun-linux-*) d="$prefix/lib/node_modules/$name/bin"; b=bun ;;
      *) exit 0 ;;
    esac
    mkdir -p "$d"
    printf '#!/bin/sh\necho %s\n' "$ver" > "$d/$b"
    chmod +x "$d/$b"
    exit 0 ;;
esac
exit 0
`
}

func (o offlineHook) npmInstalls() []string {
	var installs []string
	for _, l := range nonEmptyLines(readLog(o.npmLog)) {
		if strings.HasPrefix(l, "install ") {
			installs = append(installs, l)
		}
	}
	return installs
}

func (o offlineHook) npmCalls() []string {
	return nonEmptyLines(readLog(o.npmLog))
}
