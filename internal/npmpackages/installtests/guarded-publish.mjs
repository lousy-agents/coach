import { join } from "node:path";
import { isolate, runOrThrow } from "./isolation.mjs";

/**
 * Publishes tarballs to the local registry, and never anywhere else. A line for coach's scope in an npm settings file,
 * or an address in a package's own manifest, wins over --registry. So npm itself says where it would publish: first
 * from its settings, which sends nothing, and then in a dry run of each package, which can only read from a registry.
 */
export async function publishLocally(tarballs, { npm, registry, workspace, folder }) {
	const { env } = isolate(join(workspace, "publisher"), registry);
	const options = { cwd: folder, env };
	const refuseOther = (address, subject) => {
		if (address !== registry.url) {
			throw new Error(`refused to publish ${subject}: npm would send it to ${address ?? "an unknown address"}, not ${registry.url}`);
		}
	};

	for (const setting of ["registry", "@lousy-agents:registry"]) {
		const { stdout } = await runOrThrow([...npm, "config", "get", setting], options);
		refuseOther(stdout.trim(), `any package (${setting})`);
	}
	for (const tarball of tarballs) {
		const publish = [...npm, "publish", join(folder, tarball), "--tag", "next", "--access", "public"];
		const plan = await runOrThrow([...publish, "--dry-run"], options);
		refuseOther(/Publishing to (\S+)/.exec(plan.stdout + plan.stderr)?.[1], tarball);
		await runOrThrow(publish, options);
	}
}
