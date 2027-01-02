# The npm packages of coach

This folder turns the archives of a coach release into npm packages, which `.github/workflows/release.yml` publishes.

| Package | Contents |
| --- | --- |
| `@lousy-agents/coach` | `bin/coach.js`, a launcher that starts the binary for the machine |
| `@lousy-agents/coach-<os>-<cpu>` | The `coach` binary from one release archive, unchanged |

There is one platform package for each of `darwin-arm64`, `darwin-x64`, `linux-arm64`, `linux-x64` and `win32-x64`. The main package lists all five as optional dependencies, each at its own exact version, and the package manager installs the one that fits the machine. No package runs a script at install, because npm 12 skips install scripts by default and many companies turn them off.

The launcher needs Node.js 24 or later. That is separate from the TypeScript project scan, which needs Node.js 24 or 26.

`scripts/manifests.mjs` holds the `package.json` of every package. `npm-pages/` holds their READMEs, which npm shows on the page of each package: `main.md` for the main package, and `platform.md` for the five others. Use full addresses in the links there.

npm never changes a version that is out, so an edit needs a new release. Look at the page of the package after that release, because npm can keep old data about a package: after 0.18.0 got `latest`, npm's record of the package still had the description of the setup version.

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
2. `npm-publish` publishes the five platform packages under the tag `next`, waits up to 20 minutes until npm shows them with the content that was checked, and then publishes the main package. Its summary on the workflow run lists the digest of all six.
3. `npm-visible` waits up to 20 minutes until npm shows all six, and fails if one has other content than the package that was checked.
4. `npm-install-published` installs the version from npm on every platform. npm can show a package to one machine later than to another, so for seven minutes each test tries again while the version or its platform package is missing.
5. `npm-latest` moves `latest`, with the main package last. It leaves `latest` alone when that is a later release. A pre-release moves the tag `pre-release` instead, and never `latest`.

Nobody approves the packages in between, so a `v*` tag on a commit that passed CI is enough to publish. A plain `npm install` with a current npm gets a version only after step 5. Some people get it from step 2 on: those who ask for the version or for `next`, Yarn 4 users with a version range, and npm users whose Node.js is too old for the version that has `latest`. So [take back a bad version](#take-back-a-bad-version) at once, also when `latest` never moved.

To stop a release, cancel the workflow run before `npm-latest`, and take back what is on npm. Don't use **Re-run all jobs**: the job `release` fails on the files that it uploaded before, and npm gets nothing.

If a job fails, use **Re-run failed jobs** on the workflow run. Every step skips what is done. There are four exceptions: a signature or digest that `npm-pack` refuses, a version that is public with other content, content in `npm-install-published` that does not match its published integrity, and [a bad version](#take-back-a-bad-version). If `npm-visible` fails twice for the same package, re-run the job `npm-publish`: **Re-run failed jobs** leaves it out, because it succeeded. If npm says that it has a version and never shows it, the number is used up, most often because someone unpublished it: release a patch.

### Set up

Do this once, in this order. Until step 5, a release skips the npm jobs. Do steps 3 to 6 within two days: npm drops a new trusted publisher that has not published by then, and you would have to add it again.

The commands need `npm login`.

1. On GitHub, open the settings of the environment `release`. Under **Deployment branches and tags**, allow only a tag rule `v*`, and no branch. This must be true before step 3, whatever the switch in step 5 says. npm checks the name of the workflow and of the environment, and not the tag, so this rule alone stops a branch with a changed `release.yml` from publishing. Remove required reviewers and any wait timer, or every release waits for them. In the rules of the repository, limit who can push a `v*` tag, because that person can publish.
2. Create the six packages on npm, because a trusted publisher can only be added to a package that exists. In an empty folder:

   ```sh
   for s in -darwin-arm64 -darwin-x64 -linux-arm64 -linux-x64 -win32-x64 ""; do
     npm view "@lousy-agents/coach$s@0.0.0-setup.1" version >/dev/null 2>&1 && continue
     echo "{ \"name\": \"@lousy-agents/coach$s\", \"version\": \"0.0.0-setup.1\", \"description\": \"Setup placeholder, not a release of coach\" }" >package.json
     npm publish --access public --tag setup --registry https://registry.npmjs.org/ || break
   done
   ```

   This version stays public, and npm gives it `latest`, because it is the first. Until the first full release moves `latest`, a plain `npm install @lousy-agents/coach` gets this empty package. A pre-release doesn't move it. Don't deprecate or unpublish this version before then, because npm would give people another one, such as a release that failed its test. Never use a version that you mean to release, because npm takes each number once. Don't use `npm stage publish` here: npm then shows a placeholder, and removes the whole package, with its trusted publisher, when the staged version is rejected.
3. On npm, open the settings of each package and add a trusted publisher: GitHub Actions, repository `lousy-agents/coach`, workflow `release.yml`, environment `release`. Allow it to publish (`npm publish`) and to change tags (`npm dist-tag`). The permission for tags is off at first, and `npm trust` in npm 11.21 has no option for it.
4. On npm, set each package to require two-factor authentication and disallow tokens.
5. On GitHub, set the repository variable `COACH_NPM_RELEASE` to `true`.
6. Release a pre-release version, such as `v1.2.3-rc.1`, to rehearse everything but the move of `latest`. It is public on GitHub too, marked as a pre-release, so people who ask for no version still get the last release.

### Take back a bad version

npm never lets anyone use a version again, so a bad one can't be replaced. Don't re-run a job of its release: `npm-latest` would move the tags to it again.

1. Point `latest` back on all six packages, the main package first: `npm dist-tag add @lousy-agents/coach@<good version> latest`. If this was the first release, there is no good version, so leave `latest` and go on.
2. Point `next` back in the same way. For a bad pre-release, point `pre-release` back too, and leave `latest` alone.
3. Deprecate the bad version of all six: `npm deprecate @lousy-agents/coach@<bad version> "<reason>; use <good version>"`.
4. Release a patch.

A release for an older line, such as 1.2.4 after 1.3.0, leaves `latest` alone, but moves `next` back. A pre-release for an older line does the same to `pre-release`. The same happens when you re-run the jobs of an older version after a later one is out. Point the tag to the newest version afterwards.

### Scripts

- `send-packages.mjs` skips a version that npm has. With `--with nothing` it only lists what it would send, and asks no registry.
- `send-packages.mjs` and `await-packages.mjs` share `until-public.mjs`, which fails if npm shows other content than the packages that were packed. It looks again when npm has trouble.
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
