import { resolve } from "node:path";
import { setTimeout as wait } from "node:timers/promises";
import { runScript } from "./command.mjs";
import { isPublic, readRelease, RegistryUnavailable } from "./npm-registry.mjs";
import { readOptions } from "./options.mjs";

const options = readOptions(
	["packages", "tag", "registry", "minutes"],
	"node await-packages.mjs --packages <folder of packed tarballs> --tag <vX.Y.Z> --registry <address> --minutes <longest wait>",
);

const pause = 15_000;

await runScript("await-packages", async (signal) => {
	const { packages } = readRelease(resolve(options.packages), options.tag);
	const deadline = Date.now() + Number(options.minutes) * 60_000;
	let hidden = packages;
	let trouble;
	async function isShown(candidate) {
		try {
			return await isPublic(candidate, options.registry, signal);
		} catch (error) {
			if (!(error instanceof RegistryUnavailable)) {
				throw error;
			}
			trouble = error.message;
			return false;
		}
	}
	while (hidden.length > 0) {
		trouble = undefined;
		const shown = await Promise.all(hidden.map(isShown));
		hidden = hidden.filter((_, index) => !shown[index]);
		const list = hidden.map(({ spec }) => spec).join("\n");
		const note = trouble ? `\nThe registry had trouble at the last look: ${trouble}` : "";
		if (hidden.length > 0 && Date.now() >= deadline) {
			throw new Error(
				`these packages are not public yet:\n${list}${note}\nApprove them on npm, then run the failed jobs again. ` +
					"If npm does not list one as staged, or you rejected it, run the job npm-stage again instead.",
			);
		}
		if (hidden.length > 0) {
			console.error(`waiting for a maintainer to approve on npm, and for npm to show:\n${list}${note}`);
			await wait(Math.min(pause, deadline - Date.now()), undefined, { signal });
		}
	}
	console.log(`npm shows all of ${options.tag}`);
});
