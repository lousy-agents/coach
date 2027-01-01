import { appendFileSync } from "node:fs";
import { resolve } from "node:path";
import { runProgram, runScript } from "./command.mjs";
import { checkNpmUses, isPublic, readRelease } from "./npm-registry.mjs";
import { readOptions } from "./options.mjs";
import { releaseOption } from "./releases.mjs";
import { untilPublic } from "./until-public.mjs";

const options = readOptions(
	["packages", "tag", "registry", "with", "minutes"],
	"node send-packages.mjs --packages <folder of packed tarballs> --tag <vX.Y.Z> --registry <address> --with <publish|nothing> --minutes <longest wait for npm to show the platform packages> [--release <coach|noshow-scan>]",
	{ with: ["publish", "nothing"], ...releaseOption },
	{ release: "coach" },
);

// npm can have a version and not show it: for some minutes, or for good if the version was unpublished once. The code of
// its refusal alone proves nothing, because npm gives E409 for other conflicts too.
const alreadyThere = /\balready (been )?(published|exists)\b|\bpreviously published\b/i;

// npm writes to the public log of signatures first, and the log can have the entry of an attempt that then failed.
const aboutSignatureLog = /TLOG_|transparency log/i;

const notTrusted = /\b(ENEEDAUTH|E401)\b/;

/** Leaves out npm's notices: with provenance on, one of them names the signature log each time. */
function errorLines(output) {
	return output
		.split("\n")
		.filter((line) => line.startsWith("npm error"))
		.join("\n");
}

async function send({ spec, tarball }, signal) {
	try {
		await runProgram("npm", ["publish", tarball, "--tag", "next", "--access", "public", "--ignore-scripts"], { signal });
		return "published by this run";
	} catch (error) {
		signal.throwIfAborted();
		const reason = errorLines(error.stderr);
		if (aboutSignatureLog.test(reason) || !alreadyThere.test(reason)) {
			const hint = notTrusted.test(reason)
				? "Check the trusted publisher of this package on npm. It expires if nothing is published within two days. Do not add a token.\n"
				: "";
			throw new Error(`npm refused ${spec}, so nothing after it was sent:\n${error.stderr}${hint}`);
		}
		console.error(error.stderr);
		return "on npm already, and compared once npm shows it";
	}
}

function showOutcomes(packages, outcomes) {
	const rows = packages.map(({ spec, integrity }) => `| ${spec} | ${outcomes.get(spec) ?? "not sent"} | ${integrity} |`);
	const table = [
		"### Packages sent to npm",
		"",
		"| Package | State | Integrity |",
		"| --- | --- | --- |",
		...rows,
		"",
	].join("\n");
	console.log(table);
	if (process.env.GITHUB_STEP_SUMMARY) {
		appendFileSync(process.env.GITHUB_STEP_SUMMARY, table);
	}
}

await runScript("send-packages", async (signal) => {
	const { packages } = readRelease(resolve(options.packages), options.tag, options.release);
	if (options.with === "nothing") {
		for (const { spec } of packages) {
			console.log(`would send ${spec}`);
		}
		return;
	}
	await checkNpmUses(options.registry, signal);
	const outcomes = new Map();
	for (const candidate of packages) {
		if (await isPublic(candidate, options.registry, signal)) {
			outcomes.set(candidate.spec, "public already, with the same content");
		}
	}
	async function sendMissing(candidates) {
		for (const candidate of candidates.filter(({ spec }) => !outcomes.has(spec))) {
			outcomes.set(candidate.spec, await send(candidate, signal));
		}
	}
	const [platformPackages, main] = [packages.slice(0, -1), packages.slice(-1)];
	try {
		await sendMissing(platformPackages);
		await untilPublic(platformPackages, {
			registry: options.registry,
			minutes: options.minutes,
			advice:
				"So the main package was not sent. npm can take some minutes to show a package: run the failed jobs again. " +
				"If npm still does not show one that it says it has, its version number is used up: release a patch.",
			signal,
		});
		await sendMissing(main);
	} finally {
		showOutcomes(packages, outcomes);
	}
});
