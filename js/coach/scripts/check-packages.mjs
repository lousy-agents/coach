import { mkdtempSync, readdirSync, readFileSync, rmSync, statSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { runScript } from "./command.mjs";
import { readOptions } from "./options.mjs";
import { packRelease } from "./release-packages.mjs";

const options = readOptions(
	["archives", "tag", "packages"],
	"node check-packages.mjs --archives <folder with the release archives and checksums.txt> --tag <vX.Y.Z> --packages <folder of packed tarballs>",
);

function sameFile(expected, actual) {
	return statSync(actual).isFile() && readFileSync(expected).equals(readFileSync(actual));
}

/** Compares bytes and not contents, because npm and tar can read different files from one damaged tarball. */
function findDifferences(expected, actual, found) {
	const wanted = readdirSync(expected);
	return [
		...wanted.filter((name) => !found.includes(name)).map((name) => `${name} is missing`),
		...found.filter((name) => !wanted.includes(name)).map((name) => `${name} is not a package of this release`),
		...wanted
			.filter((name) => found.includes(name) && !sameFile(join(expected, name), join(actual, name)))
			.map((name) => `${name} differs from what this Node and npm pack from the release`),
	];
}

await runScript("check-packages", async (signal) => {
	const packages = resolve(options.packages);
	const found = readdirSync(packages);
	const expected = mkdtempSync(join(tmpdir(), "coach-packages-"));
	try {
		await packRelease({ archives: resolve(options.archives), tag: options.tag, out: expected, signal });
		const differences = findDifferences(expected, packages, found);
		if (differences.length > 0) {
			throw new Error(`the packages are not the ones of ${options.tag}:\n${differences.join("\n")}`);
		}
		console.log(`check-packages: all ${found.length} packages are the ones of ${options.tag}`);
	} finally {
		rmSync(expected, { recursive: true, force: true });
	}
});
