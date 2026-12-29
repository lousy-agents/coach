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

The script needs `npm`, `tar` and `unzip`. It writes six tarballs and publishes nothing. It writes none if:

- an archive's SHA-256 digest differs from `checksums.txt`;
- the release has an archive that no npm package covers, or lacks one that a package needs;
- a binary is not coach at the version of the tag, or is for another platform than its archive's name says.

## Check packages before they are published

```sh
node js/coach/scripts/check-packages.mjs --archives <folder> --tag v1.2.3 --packages <folder of tarballs>
```

The check packs the release again and compares every tarball byte for byte. Any change after packing makes it fail, such as an added install script or a version range. Run it with the same versions of Node.js and npm that packed the tarballs, because another version can compress the same files differently.

## Test

```sh
mise run npm-packages-acceptance
```

The specs are in `internal/npmpackages`. They pack a made-up release and run the packed launcher.
