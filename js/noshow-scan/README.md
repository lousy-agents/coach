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

## Release to npm

`release.yml` publishes the packages after coach's GitHub release, in the `noshow-npm-*` jobs. They are off until the
repository variable `NOSHOW_NPM_RELEASE` is `true`, and coach's own jobs never wait for them. A release publishes only if:

- the environment `noshow-release` has a required reviewer and allows only `v*` tags, and
- `noshow-install-desktop.yml`, started by hand, passed on the released commit, and
- the packages built for the release hold the same files and bytes as the ones that run tested, but for the version. The
  run keeps them for 30 days, so start it again if the release is later than that.

The reviewer approves twice: once to publish under the tag `next`, and once to move `latest`, after the published
version installed and scanned on Linux x64 and arm64.

Start the desktop workflow on `main` before you push the tag. If `main` has moved on, push the tag, start the workflow
on the tag, wait until it passes, and run the failed jobs again.

### Set up

Do this once, in this order, and do steps 3 to 6 within two days: npm drops a new trusted publisher that has not
published by then. The commands need `npm login`.

1. On GitHub, create the environment `noshow-release`. Add a required reviewer, and under **Deployment branches and
   tags** allow only a tag rule `v*`, and no branch. Do this first: GitHub creates a missing environment that a job
   names with no protection.
2. Create the seven packages on npm, because a trusted publisher can only be added to a package that exists. In an empty
   folder:

   ```sh
   for s in -darwin-arm64 -darwin-x64 -linux-arm64 -linux-x64 -win32-arm64 -win32-x64 ""; do
     npm view "@lousy-agents/noshow-scan$s@0.0.0-setup.1" version >/dev/null 2>&1 && continue
     echo "{ \"name\": \"@lousy-agents/noshow-scan$s\", \"version\": \"0.0.0-setup.1\", \"description\": \"Setup placeholder, not a release\" }" >package.json
     npm publish --access public --tag setup --registry https://registry.npmjs.org/ || break
   done
   ```

   This version stays public, and npm gives it `latest` until the first full release moves it.
3. On npm, add a trusted publisher to each package: GitHub Actions, repository `lousy-agents/coach`, workflow
   `release.yml`, environment `noshow-release`. Allow `npm publish` and `npm dist-tag`.
4. On npm, set each package to require two-factor authentication and disallow tokens.
5. On GitHub, set the repository variable `NOSHOW_NPM_RELEASE` to `true`.
6. Release a pre-release version, which moves `pre-release` and leaves `latest` alone.

To take back a bad version, follow [coach's steps](../coach/README.md#take-back-a-bad-version) for these seven packages.
