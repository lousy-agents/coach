# noshow-scan for npm

The source of the `@lousy-agents/noshow-scan` packages. `scripts/manifests.mjs` lists the platforms,
`scripts/pack.mjs` builds [`cmd/noshow-scan`](../../cmd/noshow-scan/README.md) for each and packs seven tarballs, and
`index.js` names the installed program.

```sh
mise run noshow-npm-test-packages   # into dist/noshow-npm, under a version that no release uses
mise exec -- node internal/npmpackages/installtests/noshow/run.mjs --packages dist/noshow-npm
```

The install test needs `mise run npm-install-tools` first, and publishes only to a registry on this machine.
CI installs them on Linux only. Start the workflow `noshow-install-desktop.yml` to install them on macOS and Windows.
Nothing publishes these packages to npm yet.
