import { execFileSync } from "node:child_process";
import { appendFileSync, cpSync, mkdirSync, mkdtempSync, readdirSync, realpathSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { parseArgs } from "node:util";
import { controlCase, npm, suites } from "./cases.mjs";
import { publishLocally } from "./guarded-publish.mjs";
import { emptyHome, isolate } from "./isolation.mjs";
import { startRegistry } from "./local-registry.mjs";

const usage = `usage: node run.mjs --packages <folder of the six tarballs> --suite <${Object.keys(suites).join("|")}>
  [--fixture <repository to scan> --findings <number>] [--pnpm <path>] [--bun <path>] [--mise <path>] [--node20 <path>] [--summary <file>]`;

function readOptions() {
	const text = { type: "string" };
	const names = ["packages", "suite", "fixture", "findings", "pnpm", "bun", "mise", "node20", "summary"];
	const { values } = parseArgs({ options: Object.fromEntries(names.map((name) => [name, text])) });
	const suite = suites[values.suite];
	const missing = ["packages", ...(suite?.tools ?? ["suite"]), ...(values.suite === "npm-only" ? [] : ["fixture", "findings"])];
	const absent = missing.filter((name) => !values[name] || (name === "suite" && !suite));
	if (absent.length > 0) {
		throw new Error(`missing or wrong: ${absent.map((name) => `--${name}`).join(", ")}\n${usage}`);
	}
	return { ...values, packages: resolve(values.packages), suite, findings: Number(values.findings) };
}

/** The six tarballs in the order of a release: the main package last, because it needs the others. */
function readTarballs(folder) {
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

async function withRegistry(workspace, folder, tarballs, work) {
	const registry = await startRegistry(join(workspace, "registry"));
	try {
		await publishLocally(tarballs, { npm: npm(12), registry, workspace, folder });
		return await work({ url: registry.url, log: registry.log, expectRunning: registry.expectRunning });
	} finally {
		await registry.stop();
	}
}

async function runCase(testCase, directory, context) {
	console.log(`          ${testCase.name} ...`);
	const started = performance.now();
	const place = {
		...isolate(directory, context.registry),
		version: context.version,
		emptyHome: () => emptyHome(directory, context.registry),
	};
	const outcome = await testCase.test(place, context).then(() => undefined, (error) => error.message);
	context.registry.expectRunning();
	return { name: testCase.name, failure: outcome, seconds: (performance.now() - started) / 1000 };
}

/** Replaces the launcher in a copy of the packages with one that starts nothing and reports success. */
function breakLauncher(source, main, destination) {
	cpSync(source, destination, { recursive: true });
	const unpacked = join(destination, "unpacked");
	mkdirSync(unpacked);
	execFileSync("tar", ["-xzf", join("..", main)], { cwd: unpacked });
	writeFileSync(join(unpacked, "package", "bin", "coach.js"), "#!/usr/bin/env node\n");
	execFileSync("tar", ["-czf", join("..", main), "package"], { cwd: unpacked });
	rmSync(unpacked, { recursive: true });
}

/** Proves on this machine that a set nobody should publish fails, so that a green run means something. */
async function runControls(workspace, folder, { main, version, inOrder }) {
	const control = async (name, id, tarballFolder, tarballs, reason) => {
		const space = join(workspace, id);
		const result = await withRegistry(space, tarballFolder, tarballs, (registry) =>
			runCase(controlCase(), join(space, "case"), { registry, version }),
		);
		const asExpected = result.failure?.includes(reason);
		return announce({ ...result, name, failure: asExpected ? undefined : `must fail with "${reason}", but: ${result.failure ?? "it passed"}` });
	};
	const host = `${process.platform}-${process.arch}`;
	const hostPackage = inOrder.find((name) => name.includes(`-${host}-`));
	const broken = join(workspace, "broken-packages");
	breakLauncher(folder, main, broken);
	return [
		await control(`control: fails without the ${host} package`, "missing", folder, [main], "is not installed"),
		await control("control: fails with a broken launcher", "broken", broken, [hostPackage, main], 'printed ""'),
	];
}

function announce(result) {
	const { name, failure, seconds } = result;
	console.log(`${failure ? "FAIL" : "ok  "}  ${seconds.toFixed(1).padStart(6)} s  ${name}${failure ? `\n${failure}` : ""}`);
	return result;
}

function report(results, summary) {
	const failed = results.filter(({ failure }) => failure);
	console.log(`${results.length - failed.length} passed, ${failed.length} failed`);
	if (summary) {
		const rows = results.map(({ name, failure, seconds }) => `| ${name} | ${failure ? "failed" : "passed"} | ${seconds.toFixed(1)} |`);
		appendFileSync(summary, `### coach from npm on ${process.platform} ${process.arch}\n\n| Case | Result | Seconds |\n| --- | --- | --- |\n${rows.join("\n")}\n\n`);
	}
	return failed.length === 0;
}

/** A file that Windows still holds must not turn the result of the cases around. */
function cleanUp(folder) {
	try {
		rmSync(folder, { recursive: true, force: true, maxRetries: 5 });
	} catch (error) {
		console.error(`could not remove ${folder}: ${error.message}`);
	}
}

async function main() {
	const options = readOptions();
	const tarballs = readTarballs(options.packages);
	const workspace = realpathSync(mkdtempSync(join(tmpdir(), "coach-install-")));
	try {
		const { version } = tarballs;
		const { fixture, findings } = options;
		const results = await withRegistry(workspace, options.packages, tarballs.inOrder, async (registry) => {
			const done = [];
			for (const [index, testCase] of options.suite.cases(options).entries()) {
				done.push(announce(await runCase(testCase, join(workspace, `case-${index}`), { registry, version, fixture, findings })));
			}
			return done;
		});
		results.push(...(await runControls(workspace, options.packages, tarballs)));
		return report(results, options.summary);
	} finally {
		cleanUp(workspace);
	}
}

try {
	process.exit((await main()) ? 0 : 1);
} catch (error) {
	console.error(`install tests: ${error.message}`);
	process.exit(1);
}
