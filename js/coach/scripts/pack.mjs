import { mkdirSync, readdirSync } from "node:fs";
import { resolve } from "node:path";
import { runScript } from "./command.mjs";
import { readOptions } from "./options.mjs";
import { packRelease } from "./release-packages.mjs";

const options = readOptions(
	["archives", "tag", "out"],
	"node pack.mjs --archives <folder with the release archives and checksums.txt> --tag <vX.Y.Z> --out <folder>",
);

await runScript("pack", async (signal) => {
	const out = resolve(options.out);
	mkdirSync(out, { recursive: true });
	const existing = readdirSync(out);
	if (existing.length > 0) {
		throw new Error(`${options.out} is not empty: it holds ${existing.join(", ")}`);
	}
	await packRelease({ archives: resolve(options.archives), tag: options.tag, out, signal });
});
