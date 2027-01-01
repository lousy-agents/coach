# @lousy-agents/noshow-scan

The [noshow-scan command](https://github.com/lousy-agents/coach/blob/main/cmd/noshow-scan/README.md) for a program
that runs on Node and wants noshow's report. It adds no command to your `PATH`, runs nothing when it is installed and
downloads nothing later.

```js
const { spawnSync } = require("node:child_process");
const { binaryPath } = require("@lousy-agents/noshow-scan");

const deadline = new Date(Date.now() + 30_000).toISOString();
const request = { schema_version: "1", root: process.cwd(), ignored: [], deadline };
// The report lists every file it checked, so it can pass spawnSync's default limit of 1 MiB.
const options = { input: JSON.stringify(request), maxBuffer: 256 * 1024 * 1024 };
const { status, stdout, stderr, error } = spawnSync(binaryPath(), [], options);
if (error || status !== 0) {
	throw error ?? new Error(String(stderr));
}
const { report } = JSON.parse(stdout);
```

`binaryPath()` looks for the program in the `node_modules` folders of the install that holds this package, so a bundler must leave the package out of its
bundle (`externals` in webpack and rspack).

The program comes in an optional dependency for each platform: Linux (glibc and musl), macOS and Windows, on x64 and
arm64. An install that leaves optional packages out has no program, and `binaryPath()` says so.
