import { setTimeout as wait } from "node:timers/promises";
import { isPublic, RegistryUnavailable } from "./npm-registry.mjs";

const pause = 15_000;

/**
 * Waits until npm shows all of the packages. Fails with the packages that are missing and the advice when the time is
 * over, and at once when npm shows one with other content.
 */
export async function untilPublic(packages, { registry, minutes, advice, signal }) {
	const deadline = Date.now() + Number(minutes) * 60_000;
	let hidden = packages;
	let trouble;
	async function isShown(candidate) {
		try {
			return await isPublic(candidate, registry, signal);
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
			throw new Error(`these packages are not public yet:\n${list}${note}\n${advice}`);
		}
		if (hidden.length > 0) {
			console.error(`waiting for npm to show:\n${list}${note}`);
			await wait(Math.min(pause, deadline - Date.now()), undefined, { signal });
		}
	}
}
