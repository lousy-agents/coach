import { spawnSync } from "node:child_process";
import { mkdtempSync, realpathSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { isolate } from "./isolation.mjs";
import { readTarballs, withRegistry } from "./published-packages.mjs";

const [folder, program, ...args] = process.argv.slice(2);
if (!program) {
	console.error("usage: node with-registry.mjs <folder of a release's tarballs> <command that gets the version as its last argument>");
	process.exit(2);
}
const packages = resolve(folder);
const { version, inOrder } = readTarballs(packages);
const workspace = realpathSync(mkdtempSync(join(tmpdir(), "coach-registry-")));
process.exitCode = await withRegistry(workspace, packages, inOrder, (registry) => {
	// The command finds its tools as it does in a release, so it keeps this environment, but for what leads npm elsewhere.
	const leadsNpm = ([name]) => /_proxy$|^npm_config_/i.test(name);
	const env = Object.fromEntries([
		...Object.entries(process.env).filter((variable) => !leadsNpm(variable)),
		...Object.entries(isolate(join(workspace, "command"), registry).env).filter(leadsNpm),
	]);
	const { status, error } = spawnSync(program, [...args, version], { env, stdio: "inherit" });
	if (error) {
		console.error(`with-registry: ${program} did not start: ${error.message}`);
	}
	return status ?? 1;
});
rmSync(workspace, { recursive: true, force: true, maxRetries: 5 });
