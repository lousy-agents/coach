import { appendFileSync } from "node:fs";
import { resolve } from "node:path";
import { runProgram, runScript } from "./command.mjs";
import { checkNpmUses, isPublic, readRelease } from "./npm-registry.mjs";
import { readOptions } from "./options.mjs";

const commands = { stage: ["stage", "publish"], publish: ["publish"], nothing: undefined };

const options = readOptions(
	["packages", "tag", "registry", "with"],
	`node send-packages.mjs --packages <folder of packed tarballs> --tag <vX.Y.Z> --registry <address> --with <${Object.keys(commands).join("|")}>`,
	{ with: Object.keys(commands) },
);

// npm documents that a version can be staged once, and not with which code or words it refuses a second try. The code
// alone proves nothing, because npm gives E409 for other conflicts too.
const alreadyThere = /\balready (been )?(staged|published|exists)\b|\bpreviously (staged|published)\b/i;

// npm writes to the public log of signatures first, and the log can have the entry of an attempt that then failed.
const aboutSignatureLog = /TLOG_|transparency log/i;

/** Leaves out npm's notices: with provenance on, one of them names the signature log each time. */
function errorLines(output) {
	return output
		.split("\n")
		.filter((line) => line.startsWith("npm error"))
		.join("\n");
}

async function send({ spec, tarball }, command, signal) {
	try {
		await runProgram("npm", [...command, tarball, "--tag", "next", "--access", "public", "--ignore-scripts"], { signal });
		return "sent by this run";
	} catch (error) {
		signal.throwIfAborted();
		const reason = errorLines(error.stderr);
		if (aboutSignatureLog.test(reason) || !alreadyThere.test(reason)) {
			throw new Error(`npm refused ${spec}, so nothing after it was sent:\n${error.stderr}`);
		}
		console.error(error.stderr);
		return "staged already, and NOT compared with the package here";
	}
}

/** Shows what the person who approves has to compare, because npm lets the workflow neither read nor approve a staged package. */
function showForApproval(packages, outcomes) {
	const rows = packages.map(({ spec, shasum, integrity }) => `| ${spec} | ${outcomes.get(spec) ?? "not sent"} | ${shasum} | ${integrity} |`);
	const table = [
		"### Compare before you approve on npm",
		"",
		"Approve a package only if npm shows the same shasum. Reject it if not: someone else staged it.",
		"",
		"| Package | State | Shasum | Integrity |",
		"| --- | --- | --- | --- |",
		...rows,
		"",
	].join("\n");
	console.log(table);
	if (process.env.GITHUB_STEP_SUMMARY) {
		appendFileSync(process.env.GITHUB_STEP_SUMMARY, table);
	}
}

await runScript("send-packages", async (signal) => {
	const { packages } = readRelease(resolve(options.packages), options.tag);
	const command = commands[options.with];
	if (!command) {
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
	try {
		for (const candidate of packages.filter(({ spec }) => !outcomes.has(spec))) {
			outcomes.set(candidate.spec, await send(candidate, command, signal));
		}
	} finally {
		showForApproval(packages, outcomes);
	}
});
