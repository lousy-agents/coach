// Installs the packed noshow-scan packages from a registry on this machine, with real package managers, and scans.
import { appendFileSync, copyFileSync, mkdirSync, mkdtempSync, readdirSync, realpathSync, rmSync, symlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { delimiter, join, resolve, sep } from "node:path";
import { parseArgs } from "node:util";
import { npm } from "../cases.mjs";
import { publishLocally } from "../guarded-publish.mjs";
import { isolate, run, runOrThrow } from "../isolation.mjs";
import { startRegistry } from "../local-registry.mjs";

const usage = "usage: node run.mjs --packages <folder of the seven tarballs> [--pnpm <path>] [--bun <path>] [--summary <file>]";
const main = "@lousy-agents/noshow-scan";
const canary = "canary-outside-the-root";
const yarn = (major) => [process.execPath, join(import.meta.dirname, "..", "tools", "node_modules", `yarn${major}`, "bin", "yarn.js")];
const onWindows = process.platform === "win32";

/** The seven tarballs, the main package last, and only under a version that no release uses. */
function readTarballs(folder) {
	const names = readdirSync(folder).filter((name) => name.endsWith(".tgz"));
	const first = names.find((name) => /^lousy-agents-noshow-scan-\d/.test(name));
	if (names.length !== 7 || !first) {
		throw new Error(`${folder} must hold noshow-scan's seven packages, and holds: ${names.join(", ")}`);
	}
	const version = first.slice("lousy-agents-noshow-scan-".length, -".tgz".length);
	if (!version.startsWith("0.0.0-test.")) {
		throw new Error(`the packages have version ${version}: these tests take only 0.0.0-test.<commit>, which no release uses`);
	}
	return { version, inOrder: [...names.filter((name) => name !== first), first] };
}

/** A repository with a missing import, and a link that leads to files outside it. */
function makeRepository(base) {
	const root = join(base, "repository");
	const outside = join(base, "outside");
	mkdirSync(root, { recursive: true });
	mkdirSync(outside);
	writeFileSync(join(root, "CLAUDE.md"), "@docs/gone.md\n");
	writeFileSync(join(outside, "CLAUDE.md"), `@${canary}.md\n`);
	// A junction needs no rights on Windows, and other systems make a symbolic link whatever the type says.
	symlinkSync(outside, join(root, "linked"), "junction");
	const throughLink = join(base, "repository-link");
	symlinkSync(root, throughLink, "junction");
	return { root, throughLink };
}

function expectScan({ program, status, stdout, stderr, message }, place) {
	if (message) {
		throw new Error(message);
	}
	if (!program.startsWith(place.project + sep) && !program.startsWith(place.home + sep)) {
		throw new Error(`the program is outside the install: ${program}`);
	}
	if (status !== 0) {
		throw new Error(`${program} ended with ${status}: ${stderr}`);
	}
	const { schema_version: schema, report } = JSON.parse(stdout);
	if (schema !== "1" || !report.findings.some((finding) => finding.path === "CLAUDE.md")) {
		throw new Error(`the scan did not find the missing import of CLAUDE.md: ${stdout}`);
	}
	if (stdout.includes(canary)) {
		throw new Error("the scan read through a link that leads out of the repository");
	}
}

async function probe(place, command, root) {
	copyFileSync(join(import.meta.dirname, "probe.mjs"), join(place.project, "probe.mjs"));
	// A decoy that comes first on PATH: a program found by its name would be this one.
	const decoys = join(place.home, "..", "decoys");
	mkdirSync(decoys, { recursive: true });
	writeFileSync(join(decoys, onWindows ? "noshow-scan.exe" : "noshow-scan"), "#!/bin/sh\nexit 97\n", { mode: 0o755 });
	const env = { ...place.env, PATH: [decoys, place.env.PATH].join(delimiter) };
	const { stdout } = await runOrThrow([...command, "probe.mjs", root], { cwd: place.project, env });
	return JSON.parse(stdout.trim().split("\n").at(-1));
}

const node = [process.execPath];

function installs(name, command, runner = node, prepare = () => {}) {
	return {
		name,
		async test(place, { version, repository }) {
			prepare(place);
			await runOrThrow([...command, `${main}@${version}`], { cwd: place.project, env: place.env });
			for (const root of [repository.root, repository.throughLink]) {
				expectScan(await probe(place, runner, root), place);
			}
		},
	};
}

function leavesOutOptional(name, command) {
	return {
		name,
		async test(place, { version, repository }) {
			await runOrThrow([...command, `${main}@${version}`], { cwd: place.project, env: place.env });
			const { code, message } = await probe(place, node, repository.root);
			if (code !== "NOSHOW_SCAN_NOT_INSTALLED" || !message.includes("--omit=optional")) {
				throw new Error(`expected a clear error about the left-out package, and got ${code}: ${message}`);
			}
		},
	};
}

const yarnProject = (settings) => ({ project }) => {
	writeFileSync(join(project, "yarn.lock"), "");
	writeFileSync(join(project, ".yarnrc.yml"), settings);
};

function cases({ pnpm, bun }) {
	const pnpmCommand = pnpm && (/\.[cm]?js$/.test(pnpm) ? [process.execPath, pnpm] : [pnpm]);
	return [
		...[11, 12].flatMap((major) => [
			installs(`npm ${major}: install`, [...npm(major), "install"]),
			leavesOutOptional(`npm ${major}: --omit=optional`, [...npm(major), "install", "--omit=optional"]),
		]),
		installs("Yarn 1: install", [...yarn(1), "add"]),
		installs("Yarn 4: node_modules", [...yarn(4), "add"], node, yarnProject("nodeLinker: node-modules\n")),
		installs("Yarn 4: Plug'n'Play", [...yarn(4), "add"], [...yarn(4), "node"], yarnProject("nodeLinker: pnp\npnpEnableEsmLoader: true\n")),
		...(pnpm ? [installs("pnpm: install", [...pnpmCommand, "add"]), leavesOutOptional("pnpm: --no-optional", [...pnpmCommand, "add", "--no-optional"])] : []),
		...(bun ? [installs("Bun: install", [bun, "add"])] : []),
	];
}

async function runCases(options, workspace, registry, version) {
	const repository = makeRepository(workspace);
	const results = [];
	for (const [index, { name, test }] of cases(options).entries()) {
		const place = isolate(join(workspace, `case-${index}`), registry);
		const failure = await test(place, { version, repository }).then(() => undefined, (error) => error.message);
		registry.expectRunning();
		console.log(`${failure ? "FAIL" : "ok  "}  ${name}${failure ? `\n${failure}` : ""}`);
		results.push({ name, failure });
	}
	return results;
}

async function testInstalls() {
	const text = { type: "string" };
	const { values } = parseArgs({ options: { packages: text, pnpm: text, bun: text, summary: text } });
	if (!values.packages) {
		throw new Error(usage);
	}
	const folder = resolve(values.packages);
	const { version, inOrder } = readTarballs(folder);
	const workspace = realpathSync(mkdtempSync(join(tmpdir(), "noshow-install-")));
	const registry = await startRegistry(join(workspace, "registry"));
	try {
		await publishLocally(inOrder, { npm: npm(12), registry, workspace, folder });
		const results = await runCases(values, workspace, registry, version);
		const failed = results.filter(({ failure }) => failure).length;
		console.log(`${results.length - failed} passed, ${failed} failed`);
		if (values.summary) {
			const rows = results.map(({ name, failure }) => `| ${name} | ${failure ? "failed" : "passed"} |`);
			appendFileSync(values.summary, `### noshow-scan from npm on ${process.platform} ${process.arch}\n\n| Case | Result |\n| --- | --- |\n${rows.join("\n")}\n\n`);
		}
		return failed === 0;
	} finally {
		await registry.stop();
		rmSync(workspace, { recursive: true, force: true, maxRetries: 5 });
	}
}

try {
	process.exit((await testInstalls()) ? 0 : 1);
} catch (error) {
	console.error(`noshow install tests: ${error.message}`);
	process.exit(1);
}
