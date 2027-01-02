import { resolve } from "node:path";
import { runScript } from "./command.mjs";
import { readRelease } from "./npm-registry.mjs";
import { readOptions } from "./options.mjs";
import { releaseOption } from "./releases.mjs";
import { untilPublic } from "./until-public.mjs";

const options = readOptions(
	["packages", "tag", "registry", "minutes"],
	"node await-packages.mjs --packages <folder of packed tarballs> --tag <vX.Y.Z> --registry <address> --minutes <longest wait> [--release <coach|noshow-scan>]",
	releaseOption,
	{ release: "coach" },
);

const publishJob = options.release === "coach" ? "npm-publish" : "noshow-npm-publish";

await runScript("await-packages", async (signal) => {
	const { packages } = readRelease(resolve(options.packages), options.tag, options.release);
	await untilPublic(packages, {
		registry: options.registry,
		minutes: options.minutes,
		advice:
			"npm can take some minutes to show a package, so run the failed jobs again. " +
			`If npm still does not show one, run the job ${publishJob} again.`,
		signal,
	});
	console.log(`npm shows all of ${options.tag}`);
});
