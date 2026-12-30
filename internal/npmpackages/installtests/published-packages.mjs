import { readdirSync } from "node:fs";
import { join } from "node:path";
import { npm } from "./cases.mjs";
import { publishLocally } from "./guarded-publish.mjs";
import { startRegistry } from "./local-registry.mjs";

/** The six tarballs in the order of a release: the main package last, because it needs the others. */
export function readTarballs(folder) {
	const names = readdirSync(folder).filter((name) => name.endsWith(".tgz"));
	const main = names.find((name) => /^lousy-agents-coach-\d/.test(name));
	if (names.length !== 6 || !main) {
		throw new Error(`${folder} must hold coach's six packages, and holds: ${names.join(", ")}`);
	}
	const version = main.slice("lousy-agents-coach-".length, -".tgz".length);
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
