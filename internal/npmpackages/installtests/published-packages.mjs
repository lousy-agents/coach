import { readdirSync } from "node:fs";
import { join } from "node:path";
import { npm } from "./cases.mjs";
import { publishLocally } from "./guarded-publish.mjs";
import { startRegistry } from "./local-registry.mjs";

const releases = [
	{ name: "coach", count: 6 },
	{ name: "noshow-scan", count: 7 },
];

/** The tarballs of coach or of noshow-scan in the order of a release: the main package last, as it needs the others. */
export function readTarballs(folder) {
	const names = readdirSync(folder).filter((name) => name.endsWith(".tgz"));
	const mainOf = ({ name }) => names.find((file) => new RegExp(`^lousy-agents-${name}-\\d`).test(file));
	const release = releases.find(mainOf);
	const main = release && mainOf(release);
	if (!main || names.length !== release.count) {
		throw new Error(`${folder} must hold coach's six packages or noshow-scan's seven, and holds: ${names.join(", ")}`);
	}
	const version = main.slice(`lousy-agents-${release.name}-`.length, -".tgz".length);
	if (!version.startsWith("0.0.0-test.")) {
		throw new Error(`the packages have version ${version}: these tests take only 0.0.0-test.<commit>, which no release uses`);
	}
	return { main, version, inOrder: [...names.filter((name) => name !== main), main] };
}

/** Runs the work with a new registry that holds these tarballs. */
export async function withRegistry(workspace, folder, tarballs, work) {
	const registry = await startRegistry(join(workspace, "registry"));
	try {
		await publishLocally(tarballs, { npm: npm(12), registry, workspace, folder });
		return await work(registry);
	} finally {
		await registry.stop();
	}
}
