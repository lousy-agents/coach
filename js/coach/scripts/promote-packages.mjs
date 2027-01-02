import { resolve } from "node:path";
import { runProgram, runScript } from "./command.mjs";
import { checkNpmUses, isPublic, latestVersion, readRelease } from "./npm-registry.mjs";
import { readOptions } from "./options.mjs";
import { releaseOption } from "./releases.mjs";

const options = readOptions(
	["packages", "tag", "registry"],
	"node promote-packages.mjs --packages <folder of packed tarballs> --tag <vX.Y.Z> --registry <address> [--release <coach|noshow-scan>]",
	releaseOption,
	{ release: "coach" },
);

const numbers = (version) => version.split("-")[0].split(".").map(Number);

const isPreRelease = (version) => version.includes("-");

function isLater(version, other) {
	const [left, right] = [numbers(version), numbers(other)];
	const index = left.findIndex((number, position) => number !== right[position]);
	return index >= 0 && left[index] > right[index];
}

await runScript("promote-packages", async (signal) => {
	const { version, packages } = readRelease(resolve(options.packages), options.tag, options.release);
	const tag = isPreRelease(version) ? "pre-release" : "latest";
	await checkNpmUses(options.registry, signal);
	if (tag === "latest") {
		const latest = await latestVersion(options.release, options.registry, signal);
		// npm can give latest to the first version of a new package, also when that is a pre-release.
		if (latest && !isPreRelease(latest) && isLater(latest, version)) {
			console.log(`latest stays at ${latest}, which is later than ${version}`);
			return;
		}
	}
	for (const candidate of packages) {
		if (!(await isPublic(candidate, options.registry, signal))) {
			throw new Error(`${candidate.spec} is not public, so ${tag} did not move`);
		}
	}
	for (const { spec } of packages) {
		await runProgram("npm", ["dist-tag", "add", spec, tag], { signal });
		console.log(`${tag} is now ${spec}`);
	}
});
