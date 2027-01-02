// Refuses the packed packages of a release unless they hold what the Mac and Windows installs tested: the same files,
// with the same bytes and modes, but for the version in each manifest. Needs tar.
import { lstatSync, mkdtempSync, readdirSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { runProgram, runScript } from "../../coach/scripts/command.mjs";
import { readOptions } from "../../coach/scripts/options.mjs";
import { versionFrom } from "../../coach/scripts/release-packages.mjs";
import { tarballName } from "../../coach/scripts/tarball-names.mjs";
import { packageNames } from "./manifests.mjs";

const options = readOptions(
	["tested", "packages", "tag", "commit"],
	"node check-tested.mjs --tested <folder of the tested tarballs> --packages <folder of the release's tarballs> --tag <vX.Y.Z> --commit <released commit>",
);

function requireExactly(folder, names) {
	const found = readdirSync(folder);
	const missing = names.filter((name) => !found.includes(name));
	const extra = found.filter((name) => !names.includes(name));
	if (missing.length > 0 || extra.length > 0) {
		throw new Error(`${folder} must hold ${names.join(", ")}. Missing: ${missing.join(", ")}. Extra: ${extra.join(", ")}`);
	}
}

/** What the tarball holds, by path: each file's mode and content, with the version taken out of the manifest. */
async function contents(tarball, version, scratch, signal) {
	const directory = mkdtempSync(join(scratch, "package-"));
	await runProgram("tar", ["-xpzf", tarball, "-C", directory], { signal });
	const found = new Map();
	for (const path of readdirSync(directory, { recursive: true }).sort()) {
		const status = lstatSync(join(directory, path));
		if (status.isDirectory()) {
			continue;
		}
		if (!status.isFile()) {
			throw new Error(`${tarball} holds ${path}, which is not a file`);
		}
		let content = readFileSync(join(directory, path));
		if (path === join("package", "package.json")) {
			content = Buffer.from(content.toString("utf8").replaceAll(JSON.stringify(version), '"<version>"'));
		}
		found.set(path, { mode: status.mode & 0o777, content });
	}
	return found;
}

function differences(name, tested, released) {
	const paths = [...new Set([...tested.keys(), ...released.keys()])];
	return paths
		.filter((path) => {
			const [left, right] = [tested.get(path), released.get(path)];
			return !left || !right || left.mode !== right.mode || !left.content.equals(right.content);
		})
		.map((path) => `${name}: ${path} differs`);
}

await runScript("check-tested", async (signal) => {
	const version = versionFrom(options.tag);
	// The commit is part of the tested version, which ties the tested set to the released commit.
	const testedVersion = `0.0.0-test.g${options.commit.slice(0, 12)}`;
	const [tested, released] = [resolve(options.tested), resolve(options.packages)];
	requireExactly(tested, packageNames.map((name) => tarballName(name, testedVersion)));
	requireExactly(released, packageNames.map((name) => tarballName(name, version)));
	const scratch = mkdtempSync(join(tmpdir(), "noshow-check-tested-"));
	try {
		const found = [];
		for (const name of packageNames) {
			const before = await contents(join(tested, tarballName(name, testedVersion)), testedVersion, scratch, signal);
			const after = await contents(join(released, tarballName(name, version)), version, scratch, signal);
			found.push(...differences(name, before, after));
		}
		if (found.length > 0) {
			throw new Error(`the release is not what the Mac and Windows installs tested:\n${found.join("\n")}`);
		}
		console.log(`check-tested: all ${packageNames.length} packages hold what was tested`);
	} finally {
		rmSync(scratch, { recursive: true, force: true });
	}
});
