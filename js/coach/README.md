# The npm packages of coach

This folder turns the archives of a coach release into npm packages. The packages are not published yet.

| Package | Contents |
| --- | --- |
| `@lousy-agents/coach` | `bin/coach.js`, a launcher that starts the binary for the machine |
| `@lousy-agents/coach-<os>-<cpu>` | The `coach` binary from one release archive, unchanged |

There is one platform package for each of `darwin-arm64`, `darwin-x64`, `linux-arm64`, `linux-x64` and `win32-x64`. The main package lists all five as optional dependencies, each at its own exact version, and the package manager installs the one that fits the machine. No package runs a script at install, because npm 12 skips install scripts by default and many companies turn them off.

The launcher needs Node.js 20 or later. That is separate from the TypeScript project scan, which needs Node.js 24 or 26.

`scripts/manifests.mjs` holds the `package.json` of every package.

## Pack a release

Put the archives and `checksums.txt` of one release in a folder, and verify the signature of `checksums.txt`, which the script does not do. Check out the tag of that release, because the binaries come from the archives but the launcher comes from the checkout. Then run this from the repository root, on macOS or Linux:

```sh
node js/coach/scripts/pack.mjs --archives <folder> --tag v1.2.3 --out <empty folder>
```

The script needs `npm`, `tar` and `unzip`. It writes six tarballs and publishes nothing. It moves them into place once all six are packed, so it writes none if:

- an archive's SHA-256 digest differs from `checksums.txt`;
- the release has an archive that no npm package covers, or lacks one that a package needs;
- a binary does not carry the version of the tag, or is for another platform than its archive's name says. This reads what Go recorded in the binary. It can't tell coach from another Go program with the same version.

## Check packages before they are published

```sh
node js/coach/scripts/check-packages.mjs --archives <folder> --tag v1.2.3 --packages <folder of tarballs>
```

The check packs the release again and compares every tarball byte for byte. Any change after packing makes it fail, such as an added install script or a version range. Run it with the same versions of Node.js and npm that packed the tarballs, because another version can compress the same files differently.

## Release to npm

The npm jobs in `.github/workflows/release.yml` run after the GitHub release is public, while the repository variable `COACH_NPM_RELEASE` is `true`:

1. `npm-pack` verifies the release's signature, then packs and checks the packages.
2. `npm-stage` stages them on npm under the tag `next`, with the main package last. Its summary on the workflow run lists the shasum of all six.
3. `npm-approval` waits up to an hour until a maintainer has [approved all six on npm](#approve-a-release), and prints the ones that are missing.
4. `npm-install-published` installs the version from npm on every platform.
5. `npm-latest` moves `latest`, with the main package last. It leaves `latest` alone when that is a later release. A pre-release moves the tag `pre-release` instead, and never `latest`.

If a job fails, use **Re-run failed jobs** on the workflow run. Every step skips what is done. There are three exceptions: a signature or digest that `npm-pack` refuses, a package that npm [doesn't list as staged](#approve-a-release), and [a bad version](#take-back-a-bad-version).

### Set up

Do this once, in this order. Until step 5, a release skips the npm jobs. Do steps 3 to 6 within two days, including the approval on npm: npm drops a new trusted publisher that has not published by then, and you would have to add it again.

The commands need npm 11.15 or later, and `npm login`.

1. On GitHub, open the settings of the environment `release`. Allow deployments from tags that match `v*` only: npm checks the name of the workflow and of the environment, and not the tag. If the environment has required reviewers, `npm-stage` and `npm-latest` each wait for a reviewer too.
2. Create the six packages on npm. A trusted publisher can only be added to a package that exists, and npm's documented way to create one is to stage a first version. In an empty folder, for `@lousy-agents/coach` and for each name that ends in `-darwin-arm64`, `-darwin-x64`, `-linux-arm64`, `-linux-x64` and `-win32-x64`:

   ```sh
   echo '{ "name": "@lousy-agents/coach", "version": "0.0.0-setup" }' >package.json
   npm stage publish --access public --tag setup
   ```

   npm then shows a public placeholder, `0.0.0-stage`. Never use a version that you mean to release, because npm takes each number once. #1534 records whether the placeholder is enough. Reject the staged `0.0.0-setup` once the trusted publisher is there.
3. On npm, open the settings of each package and add a trusted publisher: GitHub Actions, repository `lousy-agents/coach`, workflow `release.yml`, environment `release`. Allow it to stage versions and to change tags. Don't allow it to publish. The permission for tags is off at first, and `npm trust` in npm 11.21 has no option for it.
4. On npm, set each package to require two-factor authentication and disallow tokens.
5. On GitHub, set the repository variable `COACH_NPM_RELEASE` to `true`.
6. Release a pre-release version, such as `v1.2.3-rc.1`, to rehearse everything but the move of `latest`. It is public on GitHub too, marked as a pre-release, so people who ask for no version still get the last release.

### Approve a release

Anyone who may write to a package can stage a version of it, and the workflow can't look at what is staged. Your comparison is what keeps other content out.

1. On the workflow run, open the summary of `npm-stage`. It has the shasum and integrity of each package.
2. On npm, open **Staged Packages**, or run `npm stage list @lousy-agents/coach-linux-x64` and `npm stage view <stage id>` for each package.
3. Compare the shasum of all six, and check that the publisher is this repository's workflow. Look twice at a package that the summary marks as not compared.
4. If one differs, run `npm stage reject <stage id>`, approve none, and find out who staged it.
5. If all six match, approve the platform packages first and `@lousy-agents/coach` last, on the website or with `npm stage approve <stage id>`. npm asks for the second factor.

If the hour passes first, approve the packages and then re-run the failed jobs. If npm doesn't list one of the six, or you rejected one, re-run the job `npm-stage`: **Re-run failed jobs** leaves it out, because it succeeded.

### Take back a bad version

npm never lets anyone use a version again, so a bad one can't be replaced. Don't re-run a job of its release: `npm-latest` would move the tags to it again.

1. Point `latest` back on all six packages, the main package first: `npm dist-tag add @lousy-agents/coach@<good version> latest`. If this was the first release, there is no good version, so leave `latest` and go on.
2. Point `next` back in the same way. For a bad pre-release, point `pre-release` back too, and leave `latest` alone.
3. Deprecate the bad version of all six: `npm deprecate @lousy-agents/coach@<bad version> "<reason>; use <good version>"`.
4. Release a patch.

A release for an older line, such as 1.2.4 after 1.3.0, leaves `latest` alone, but moves `next` back. A pre-release for an older line does the same to `pre-release`. Point the tag to the newest version afterwards.

### Scripts

- `send-packages.mjs` skips a version that is public or staged. With `--with nothing` it only lists what it would send, and asks no registry.
- `await-packages.mjs` fails if npm shows other content than the packages that were packed. It looks again when npm has trouble.
- `promote-packages.mjs` moves `latest`, or `pre-release` for a pre-release.

`mise run npm-release-acceptance` rehearses them against a registry on your machine.

## Test

```sh
mise run npm-packages-acceptance
```

The specs are in `internal/npmpackages`. They pack a made-up release and run the packed launcher.

To install a packed set with real package managers, pack this commit and publish it to a registry on your machine. Packing needs [GoReleaser](https://goreleaser.com/) on your `PATH`; installing needs Linux on x64, and `jq`:

```sh
mise run npm-test-packages
mise run npm-install-tests
```

These tests are in `internal/npmpackages/installtests`. They never publish to public npm: every npm command gets settings that name only the local registry, npm says where it would publish before each publish, and requests to any other host go to a closed port.
